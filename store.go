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
	db *sql.DB
	mu sync.Mutex // serializa validação de conflito + escrita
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
	hide_console    INTEGER NOT NULL DEFAULT 1
);
CREATE TABLE IF NOT EXISTS config (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);`

const serverCols = `id, name, game, install_dir, map, session_name, port, query_port, rcon_port,
	max_players, server_password, admin_password, mods, cluster_id, extra_args, battleye, auto_restart, created_at, hide_console`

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
	s := &Store{db: db}
	if err := s.importLegacyJSON(dir); err != nil {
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
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('servers') WHERE name = 'hide_console'`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		_, err := db.Exec(`ALTER TABLE servers ADD COLUMN hide_console INTEGER NOT NULL DEFAULT 1`)
		return err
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
		&sv.ExtraArgs, &sv.BattlEye, &sv.AutoRestart, &created, &sv.HideConsole)
	if err != nil {
		return sv, err
	}
	sv.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	return sv, nil
}

func serverArgs(sv Server) []any {
	return []any{sv.ID, sv.Name, sv.Game, sv.InstallDir, sv.Map, sv.SessionName, sv.Port, sv.QueryPort,
		sv.RCONPort, sv.MaxPlayers, sv.ServerPassword, sv.AdminPassword, sv.Mods, sv.ClusterID,
		sv.ExtraArgs, sv.BattlEye, sv.AutoRestart, sv.CreatedAt.UTC().Format(time.RFC3339Nano), sv.HideConsole}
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
	return out, rows.Err()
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
	_, err = s.db.Exec(`INSERT INTO servers (`+serverCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, serverArgs(sv)...)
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
		battleye=?, auto_restart=?, hide_console=? WHERE id=?`, append(append(a[1:17:17], sv.HideConsole), sv.ID)...)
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
	return PanelConfig{SteamCMDPath: s.getConfig("steamcmdPath"), Language: lang, CurseForgeKey: s.getConfig("curseforgeKey")}
}

func (s *Store) SetConfig(c PanelConfig) error {
	if err := s.setConfig("steamcmdPath", strings.Trim(strings.TrimSpace(c.SteamCMDPath), `"`)); err != nil {
		return err
	}
	if err := s.setConfig("curseforgeKey", strings.TrimSpace(c.CurseForgeKey)); err != nil {
		return err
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
		if _, err := tx.Exec(`INSERT OR IGNORE INTO servers (`+serverCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, serverArgs(sv)...); err != nil {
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
