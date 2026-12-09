package main

import (
	"os"
	"path/filepath"
	"testing"
)

func testServer(name, dir string, port int) Server {
	return Server{Name: name, Game: "ASA", InstallDir: dir, Port: port, RCONPort: port + 20000, MaxPlayers: 10}
}

func TestStoreCRUD(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	a, err := s.Create(testServer("A", `C:\ark\a`, 7777))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(testServer("B", `C:\ark\b`, 7777)); err == nil {
		t.Fatal("esperava conflito de porta")
	}
	if _, err := s.Create(testServer("B", `C:\ark\a`, 7790)); err == nil {
		t.Fatal("esperava conflito de pasta")
	}

	a.Name, a.AutoRestart, a.Mods = "A2", true, "1, 2"
	if _, err := s.Update(a.ID, a); err != nil {
		t.Fatal(err)
	}
	got, ok := s.Get(a.ID)
	if !ok || got.Name != "A2" || !got.AutoRestart || got.Mods != "1,2" || got.SessionName != "A" {
		t.Fatalf("update não persistiu: %+v", got)
	}

	if err := s.SetConfig(PanelConfig{SteamCMDPath: `"C:\steamcmd\steamcmd.exe"`}); err != nil {
		t.Fatal(err)
	}
	if c := s.Config(); c.SteamCMDPath != `C:\steamcmd\steamcmd.exe` || c.Theme != "light" {
		t.Fatalf("config = %+v", c)
	}
	if err := s.SetConfig(PanelConfig{Theme: "dark"}); err != nil {
		t.Fatal(err)
	}
	if c := s.Config(); c.Theme != "dark" {
		t.Fatalf("tema = %q", c.Theme)
	}
	if err := s.SetConfig(PanelConfig{Theme: "roxo"}); err != nil {
		t.Fatal(err)
	}
	if c := s.Config(); c.Theme != "light" {
		t.Fatalf("tema inválido virou %q", c.Theme)
	}

	if err := s.Delete(a.ID); err != nil {
		t.Fatal(err)
	}
	if len(s.List()) != 0 {
		t.Fatal("delete não removeu")
	}
}

func TestStoreImportsLegacyJSON(t *testing.T) {
	dir := t.TempDir()
	legacy := `{"config":{"steamcmdPath":"C:\\steamcmd\\steamcmd.exe"},"servers":[{"id":"abc123","name":"Velho","game":"ASE","installDir":"C:\\ark\\velho","map":"TheIsland","port":7777,"queryPort":27015,"rconPort":27020,"maxPlayers":20,"battlEye":true}]}`
	if err := os.WriteFile(filepath.Join(dir, "servers.json"), []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	sv, ok := s.Get("abc123")
	if !ok || sv.Name != "Velho" || sv.QueryPort != 27015 || !sv.BattlEye {
		t.Fatalf("importação falhou: %+v", sv)
	}
	if s.Config().SteamCMDPath != `C:\steamcmd\steamcmd.exe` {
		t.Fatal("config não importada")
	}
	if _, err := os.Stat(filepath.Join(dir, "servers.json.importado")); err != nil {
		t.Fatal("servers.json não foi renomeado")
	}
	s.Close()

	// reabrir não deve duplicar nada
	s, err = OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if n := len(s.List()); n != 1 {
		t.Fatalf("esperava 1 servidor, veio %d", n)
	}
}
