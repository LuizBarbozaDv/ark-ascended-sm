package main

import (
	"database/sql"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Banco criado antes da coluna hide_console: deve ganhar a coluna com padrão ligado.
func TestMigraHideConsole(t *testing.T) {
	dir := t.TempDir()
	old := strings.Replace(schemaSQL, ",\n\thide_console    INTEGER NOT NULL DEFAULT 1", "", 1)
	if old == schemaSQL {
		t.Fatal("não consegui montar o esquema antigo")
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(filepath.Join(dir, "panel.db")))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(old); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO servers (id, name, game, install_dir, port, rcon_port, created_at)
		VALUES ('x', 'Antigo', 'ASA', 'C:\ark\x', 7777, 27020, '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	sv, ok := s.Get("x")
	if !ok || !sv.HideConsole {
		t.Fatalf("servidor antigo deveria vir com HideConsole ligado: %+v", sv)
	}
	sv.HideConsole = false
	if _, err := s.Update("x", sv); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get("x"); got.HideConsole {
		t.Fatal("desligar HideConsole não persistiu")
	}
}

func TestLaunchArgsConsole(t *testing.T) {
	sv := testServer("A", `C:\ark\a`, 7777)
	sv.HideConsole = true
	if slices.Contains(sv.LaunchArgs(), "-log") {
		t.Fatal("com HideConsole não deve passar -log")
	}
	sv.HideConsole = false
	if !slices.Contains(sv.LaunchArgs(), "-log") {
		t.Fatal("sem HideConsole deve passar -log")
	}
}
