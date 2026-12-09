package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// Programas abertos de dentro de um app empacotado (MSIX — por exemplo, clicando num
// link dentro do app Claude) têm o AppData virtualizado: o que gravam em %APPDATA% vai
// para %LOCALAPPDATA%\Packages\<app>\LocalCache\Roaming. Se o painel foi aberto assim,
// os servidores cadastrados ficam nessa cópia e não aparecem quando o painel é aberto
// normalmente. Ao abrir normalmente, trazemos esses dados e renomeamos a cópia para
// .importado, para não importar de novo.

var errSameDB = errors.New("é o próprio banco")

func virtualizedCopies() []string {
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return nil
	}
	m, _ := filepath.Glob(filepath.Join(local, "Packages", "*", "LocalCache", "Roaming", "ArkAscendedSM", "panel.db"))
	return m
}

// ensureDBID grava um identificador único do banco, usado para reconhecer o próprio
// arquivo quando o painel roda virtualizado (aí o caminho "virtual" é ele mesmo).
func (s *Store) ensureDBID() error {
	if s.getConfig("dbid") != "" {
		return nil
	}
	return s.setConfig("dbid", newID()+newID())
}

func (s *Store) importVirtualized() {
	for _, p := range virtualizedCopies() {
		n, err := s.importOtherDB(p)
		if errors.Is(err, errSameDB) {
			continue
		}
		if err != nil {
			log.Printf("importando %s: %v", p, err)
			continue
		}
		log.Printf("Importados %d servidor(es) de %s.", n, p)
		if err := os.Rename(p, p+".importado"); err != nil {
			log.Printf("renomeando %s: %v", p, err)
		}
		_ = os.Remove(p + "-wal")
		_ = os.Remove(p + "-shm")
	}
}

// importOtherDB copia para este banco os servidores e configurações de outro panel.db
// que ainda não existem aqui (mesmo id, pasta ou portas em uso ficam de fora).
func (s *Store) importOtherDB(path string) (int, error) {
	o, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return 0, err
	}
	defer o.Close()
	o.SetMaxOpenConns(1)
	var theirID string
	_ = o.QueryRow(`SELECT value FROM config WHERE key = 'dbid'`).Scan(&theirID)
	if theirID != "" && theirID == s.getConfig("dbid") {
		return 0, errSameDB
	}
	if err := migrate(o); err != nil {
		return 0, err
	}
	rows, err := o.Query(`SELECT ` + serverCols + ` FROM servers ORDER BY created_at, id`)
	if err != nil {
		return 0, err
	}
	var theirs []Server
	for rows.Next() {
		sv, err := scanServer(rows)
		if err != nil {
			rows.Close()
			return 0, err
		}
		theirs = append(theirs, sv)
	}
	rows.Close()
	cfg := map[string]string{}
	if crow, err := o.Query(`SELECT key, value FROM config`); err == nil {
		for crow.Next() {
			var k, v string
			if crow.Scan(&k, &v) == nil && k != "dbid" {
				cfg[k] = v
			}
		}
		crow.Close()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	mine, err := s.list()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, sv := range theirs {
		if _, exists := s.Get(sv.ID); exists {
			continue
		}
		if err := sv.conflictWith(mine); err != nil {
			log.Printf("servidor %q não importado: %v", sv.Name, err)
			continue
		}
		if _, err := s.db.Exec(`INSERT INTO servers (`+serverCols+`) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`, serverArgs(sv)...); err != nil {
			return n, fmt.Errorf("importando servidor %q: %w", sv.Name, err)
		}
		mine = append(mine, sv)
		n++
	}
	for k, v := range cfg {
		if s.getConfig(k) == "" {
			if err := s.setConfig(k, v); err != nil {
				return n, err
			}
		}
	}
	return n, nil
}
