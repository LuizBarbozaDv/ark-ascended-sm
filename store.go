package main

// Todo o acesso ao banco fica neste arquivo. Para migrar para outro banco
// (ex: PostgreSQL) basta reimplementar o Store mantendo os mesmos métodos.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db  *sql.DB
	dir string     // pasta de dados do painel (banco, SteamCMD baixado)
	mu  sync.Mutex // serializa validação de conflito + escrita
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS servers (
	id              TEXT PRIMARY KEY,
	name            TEXT NOT NULL,
	game            TEXT NOT NULL,
	install_dir     TEXT NOT NULL,
	map             TEXT NOT NULL DEFAULT '',
	session_name    TEXT NOT NULL DEFAULT '',
	port            INTEGER NOT NULL,
	query_port      INTEGER NOT NULL DEFAULT 0,
	rcon_port       INTEGER NOT NULL,
	max_players     INTEGER NOT NULL DEFAULT 70,
	server_password TEXT NOT NULL DEFAULT '',
	admin_password  TEXT NOT NULL DEFAULT '',
	mods            TEXT NOT NULL DEFAULT '',
	cluster_id      TEXT NOT NULL DEFAULT '',
	extra_args      TEXT NOT NULL DEFAULT '',
	battleye        INTEGER NOT NULL DEFAULT 0,
	auto_restart    INTEGER NOT NULL DEFAULT 0,
	created_at      TEXT NOT NULL,
	hide_console    INTEGER NOT NULL DEFAULT 1,
	crossplay       INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS config (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS clusters (
	id          TEXT PRIMARY KEY,
	name        TEXT NOT NULL,
	cluster_key TEXT NOT NULL UNIQUE,
	dir         TEXT NOT NULL DEFAULT '',
	created_at  TEXT NOT NULL
);`

const serverCols = `id, name, game, install_dir, map, session_name, port, query_port, rcon_port,
	max_players, server_password, admin_password, mods, cluster_id, extra_args, battleye, auto_restart, created_at, hide_console, crossplay`

func OpenStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.ToSlash(filepath.Join(dir, "panel.db")) +
		"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf(L("criando tabelas: %w", "creating tables: %w"), err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf(L("atualizando o banco: %w", "updating the database: %w"), err)
	}
	s := &Store{db: db, dir: dir}
	if err := s.importLegacyJSON(dir); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.adoptLegacyClusters(); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.ensureDBID(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// migrate acrescenta colunas criadas depois da primeira versão do banco.
func migrate(db *sql.DB) error {
	if _, err := addColumn(db, "hide_console", "INTEGER NOT NULL DEFAULT 1"); err != nil {
		return err
	}
	added, err := addColumn(db, "crossplay", "INTEGER NOT NULL DEFAULT 0")
	if err != nil || !added {
		return err
	}
	return moveCrossplayArgs(db)
}

// addColumn cria a coluna em servers se ela ainda não existir e diz se criou.
func addColumn(db *sql.DB, name, def string) (bool, error) {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('servers') WHERE name = ?`, name).Scan(&n); err != nil {
		return false, err
	}
	if n > 0 {
		return false, nil
	}
	_, err := db.Exec(`ALTER TABLE servers ADD COLUMN ` + name + ` ` + def)
	return err == nil, err
}

// moveCrossplayArgs passa o -ServerPlatform (e o -crossplay) que estava nos argumentos
// extras para a opção Crossplay, criada depois. Assim a caixa já aparece marcada.
func moveCrossplayArgs(db *sql.DB) error {
	rows, err := db.Query(`SELECT id, extra_args FROM servers`)
	if err != nil {
		return err
	}
	type fix struct {
		id, extra string
		on        bool
	}
	var fixes []fix
	for rows.Next() {
		var id, extra string
		if err := rows.Scan(&id, &extra); err != nil {
			rows.Close()
			return err
		}
		if rest, on, found := splitCrossplayArgs(extra); found {
			fixes = append(fixes, fix{id, rest, on})
		}
	}
	rows.Close()
	for _, f := range fixes {
		if _, err := db.Exec(`UPDATE servers SET extra_args = ?, crossplay = ? WHERE id = ?`, f.extra, f.on, f.id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) Close() error { return s.db.Close() }

// --- servidores ---

type scanner interface{ Scan(...any) error }

func scanServer(r scanner) (Server, error) {
	var sv Server
	var created string
	err := r.Scan(&sv.ID, &sv.Name, &sv.Game, &sv.InstallDir, &sv.Map, &sv.SessionName, &sv.Port, &sv.QueryPort,
		&sv.RCONPort, &sv.MaxPlayers, &sv.ServerPassword, &sv.AdminPassword, &sv.Mods, &sv.ClusterID,
		&sv.ExtraArgs, &sv.BattlEye, &sv.AutoRestart, &created, &sv.HideConsole, &sv.Crossplay)
	if err != nil {
		return sv, err
	}
	sv.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return sv, nil
}

func serverArgs(sv Server) []any {
	return []any{sv.ID, sv.Name, sv.Game, sv.InstallDir, sv.Map, sv.SessionName, sv.Port, sv.QueryPort,
		sv.RCONPort, sv.MaxPlayers, sv.ServerPassword, sv.AdminPassword, sv.Mods, sv.ClusterID,
		sv.ExtraArgs, sv.BattlEye, sv.AutoRestart, sv.CreatedAt.UTC().Format(time.RFC3339Nano), sv.HideConsole, sv.Crossplay}
}

func (s *Store) list() ([]Server, error) {
	rows, err := s.db.Query(`SELECT ` + serverCols + ` FROM servers ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Server{}
	for rows.Next() {
		sv, err := scanServer(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sv)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	dirs := s.clusterDirs()
	for i := range out {
		out[i].ClusterDir = dirs[out[i].ClusterID]
	}
	return out, nil
}

func (s *Store) List() []Server {
	out, err := s.list()
	if err != nil {
		log.Printf("banco: listando servidores: %v", err)
		return []Server{}
	}
	return out
}

func (s *Store) Get(id string) (Server, bool) {
	sv, err := scanServer(s.db.QueryRow(`SELECT `+serverCols+` FROM servers WHERE id = ?`, id))
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("banco: lendo servidor %s: %v", id, err)
		}
		return Server{}, false
	}
	sv.ClusterDir = s.clusterDirs()[sv.ClusterID]
	return sv, true
}

func (s *Store) Create(sv Server) (Server, error) {
	if err := sv.normalize(); err != nil {
		return Server{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	others, err := s.list()
	if err != nil {
		return Server{}, err
	}
	sv.ID = newID()
	sv.CreatedAt = time.Now()
	if err := sv.conflictWith(others); err != nil {
		return Server{}, err
	}
	_, err = s.db.Exec(`INSERT INTO servers (`+serverCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, serverArgs(sv)...)
	if err != nil {
		return Server{}, err
	}
	return sv, nil
}

func (s *Store) Update(id string, sv Server) (Server, error) {
	if err := sv.normalize(); err != nil {
		return Server{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.Get(id)
	if !ok {
		return Server{}, errNotFound
	}
	others, err := s.list()
	if err != nil {
		return Server{}, err
	}
	sv.ID, sv.CreatedAt = cur.ID, cur.CreatedAt
	if err := sv.conflictWith(others); err != nil {
		return Server{}, err
	}
	a := serverArgs(sv)
	_, err = s.db.Exec(`UPDATE servers SET name=?, game=?, install_dir=?, map=?, session_name=?, port=?, query_port=?,
		rcon_port=?, max_players=?, server_password=?, admin_password=?, mods=?, cluster_id=?, extra_args=?,
		battleye=?, auto_restart=?, hide_console=?, crossplay=? WHERE id=?`, append(a[1:17:17], sv.HideConsole, sv.Crossplay, sv.ID)...)
	if err != nil {
		return Server{}, err
	}
	return sv, nil
}

func (s *Store) Delete(id string) error {
	res, err := s.db.Exec(`DELETE FROM servers WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errNotFound
	}
	return nil
}

// --- clusters ---
// Servidores no mesmo cluster têm servers.cluster_id = clusters.cluster_key.

func scanCluster(r scanner) (Cluster, error) {
	var c Cluster
	var created string
	if err := r.Scan(&c.ID, &c.Name, &c.Key, &c.Dir, &created); err != nil {
		return c, err
	}
	c.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return c, nil
}

func (s *Store) Clusters() []Cluster {
	out := []Cluster{}
	rows, err := s.db.Query(`SELECT id, name, cluster_key, dir, created_at FROM clusters ORDER BY created_at, id`)
	if err != nil {
		log.Printf("banco: listando clusters: %v", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scanCluster(rows)
		if err != nil {
			log.Printf("banco: lendo cluster: %v", err)
			continue
		}
		out = append(out, c)
	}
	return out
}

func (s *Store) Cluster(id string) (Cluster, bool) {
	c, err := scanCluster(s.db.QueryRow(`SELECT id, name, cluster_key, dir, created_at FROM clusters WHERE id = ?`, id))
	return c, err == nil
}

// clusterDirs devolve a pasta compartilhada de cada cluster, pela chave.
func (s *Store) clusterDirs() map[string]string {
	out := map[string]string{}
	for _, c := range s.Clusters() {
		out[c.Key] = c.Dir
	}
	return out
}

func (s *Store) CreateCluster(c Cluster) error {
	_, err := s.db.Exec(`INSERT INTO clusters (id, name, cluster_key, dir, created_at) VALUES (?,?,?,?,?)`,
		c.ID, c.Name, c.Key, c.Dir, c.CreatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *Store) UpdateCluster(c Cluster) error {
	_, err := s.db.Exec(`UPDATE clusters SET name = ?, dir = ? WHERE id = ?`, c.Name, c.Dir, c.ID)
	return err
}

// DeleteCluster apaga o cluster e tira os servidores dele.
func (s *Store) DeleteCluster(c Cluster) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE servers SET cluster_id = '' WHERE cluster_id = ?`, c.Key); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM clusters WHERE id = ?`, c.ID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SetServerClusterKey(serverID, key string) error {
	res, err := s.db.Exec(`UPDATE servers SET cluster_id = ? WHERE id = ?`, key, serverID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errNotFound
	}
	return nil
}

// adoptLegacyClusters cria um cluster para cada Cluster ID digitado à mão nas versões
// antigas (antes da aba Cluster), sem pasta compartilhada, para não mudar o comportamento.
func (s *Store) adoptLegacyClusters() error {
	rows, err := s.db.Query(`SELECT DISTINCT cluster_id FROM servers WHERE cluster_id <> ''
		AND cluster_id NOT IN (SELECT cluster_key FROM clusters)`)
	if err != nil {
		return err
	}
	var keys []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			rows.Close()
			return err
		}
		keys = append(keys, k)
	}
	rows.Close()
	for _, k := range keys {
		if err := s.CreateCluster(Cluster{ID: newID(), Name: k, Key: k, CreatedAt: time.Now()}); err != nil {
			return err
		}
	}
	return nil
}

// --- configurações do painel (chave/valor) ---

func (s *Store) getConfig(key string) string {
	var v string
	if err := s.db.QueryRow(`SELECT value FROM config WHERE key = ?`, key).Scan(&v); err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Printf("banco: lendo config %s: %v", key, err)
	}
	return v
}

func (s *Store) setConfig(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO config (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

func (s *Store) Config() PanelConfig {
	lang := s.getConfig("language")
	if lang != "en" {
		lang = "pt-BR"
	}
	return PanelConfig{SteamCMDPath: s.getConfig("steamcmdPath"), Language: lang, CurseForgeKey: s.getConfig("curseforgeKey"),
		Theme: normTheme(s.getConfig("theme"))}
}

func (s *Store) SetConfig(c PanelConfig) error {
	// O SteamCMD agora é baixado pelo painel; só grava o caminho quando alguém o informa
	// (instalações antigas continuam usando o que já tinham).
	if p := strings.Trim(strings.TrimSpace(c.SteamCMDPath), `"`); p != "" {
		if err := s.setConfig("steamcmdPath", p); err != nil {
			return err
		}
	}
	if err := s.setConfig("curseforgeKey", strings.TrimSpace(c.CurseForgeKey)); err != nil {
		return err
	}
	if c.Theme != "" {
		if err := s.setConfig("theme", normTheme(c.Theme)); err != nil {
			return err
		}
	}
	if c.Language != "" {
		lang := c.Language
		if lang != "en" {
			lang = "pt-BR"
		}
		return s.setConfig("language", lang)
	}
	return nil
}

// --- migração do formato antigo ---

// importLegacyJSON importa o servers.json da versão anterior (uma única vez)
// e o renomeia para servers.json.importado.
func (s *Store) importLegacyJSON(dir string) error {
	path := filepath.Join(dir, "servers.json")
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var legacy struct {
		Config  PanelConfig `json:"config"`
		Servers []Server    `json:"servers"`
	}
	if err := json.Unmarshal(b, &legacy); err != nil {
		return fmt.Errorf("lendo %s para importar: %w", path, err)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, sv := range legacy.Servers {
		sv.HideConsole = true
		if sv.CreatedAt.IsZero() {
			sv.CreatedAt = time.Now()
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO servers (`+serverCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, serverArgs(sv)...); err != nil {
			return fmt.Errorf("importando servidor %q: %w", sv.Name, err)
		}
	}
	if legacy.Config.SteamCMDPath != "" {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO config (key, value) VALUES ('steamcmdPath', ?)`, legacy.Config.SteamCMDPath); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("Importados %d servidor(es) de %s para o banco SQLite.", len(legacy.Servers), path)
	return os.Rename(path, path+".importado")
}

// normTheme aceita só os temas conhecidos; qualquer outro valor vira o claro.
func normTheme(t string) string {
	switch t {
	case "dark", "system":
		return t
	}
	return "light"
}
