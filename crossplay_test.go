package main

import (
	"slices"
	"testing"
)

func TestSplitCrossplayArgs(t *testing.T) {
	cases := []struct {
		in, rest  string
		on, found bool
	}{
		{"-servergamelog -ServerPlatform=ALL -crossplay -PreventHibernation", "-servergamelog -PreventHibernation", true, true},
		{"-ServerPlatform=PC", "", false, true},
		{"-serverplatform=PC+XSX+PS5", "", true, true},
		{"-crossplay", "", true, true},
		{"-servergamelog", "-servergamelog", false, false},
		{"", "", false, false},
	}
	for _, c := range cases {
		rest, on, found := splitCrossplayArgs(c.in)
		if rest != c.rest || on != c.on || found != c.found {
			t.Errorf("splitCrossplayArgs(%q) = %q, %v, %v", c.in, rest, on, found)
		}
	}
}

func TestLaunchArgsCrossplay(t *testing.T) {
	sv := Server{Map: "TheIsland_WP", Port: 7777, RCONPort: 27020, MaxPlayers: 10, Crossplay: true}
	if !slices.Contains(sv.LaunchArgs(), "-ServerPlatform=ALL") {
		t.Fatalf("crossplay ligado sem -ServerPlatform=ALL: %v", sv.LaunchArgs())
	}
	sv.ExtraArgs = "-ServerPlatform=PC+XSX"
	n := 0
	for _, a := range sv.LaunchArgs() {
		if hasDashArg(a, "serverplatform") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("-ServerPlatform repetido: %v", sv.LaunchArgs())
	}
	sv.Crossplay, sv.ExtraArgs = false, ""
	if slices.Contains(sv.LaunchArgs(), "-ServerPlatform=ALL") {
		t.Fatal("crossplay desligado não deve passar -ServerPlatform")
	}
}

func TestMigrateMovesCrossplay(t *testing.T) {
	st, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	sv := Server{Name: "x", Game: "ASA", InstallDir: t.TempDir(), Map: "TheIsland_WP", Port: 7777, QueryPort: 27015,
		RCONPort: 27020, MaxPlayers: 10, AdminPassword: "abc12345", ExtraArgs: "-ServerPlatform=ALL -servergamelog"}
	created, err := st.Create(sv)
	if err != nil {
		t.Fatal(err)
	}
	// simula um banco antigo: sem a coluna, com o argumento só nos extras
	if _, err := st.db.Exec(`ALTER TABLE servers DROP COLUMN crossplay`); err != nil {
		t.Fatal(err)
	}
	if err := migrate(st.db); err != nil {
		t.Fatal(err)
	}
	got, ok := st.Get(created.ID)
	if !ok || !got.Crossplay || got.ExtraArgs != "-servergamelog" {
		t.Fatalf("depois da migração: crossplay=%v extras=%q", got.Crossplay, got.ExtraArgs)
	}
}
