package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTraducoesCompletas(t *testing.T) {
	for _, s := range Schema {
		if _, ok := schemaEN[s.Key]; !ok {
			t.Errorf("sem tradução: %s", s.Key)
		}
		if _, ok := groupEN[s.Group]; !ok {
			t.Errorf("grupo sem tradução: %s", s.Group)
		}
	}
	for _, tb := range ConfigTabs {
		if _, ok := tabEN[tb.ID]; !ok {
			t.Errorf("aba sem tradução: %s", tb.ID)
		}
	}
	setLang("en")
	defer setLang("pt-BR")
	if localSchema()[0].Label != "Overall XP" || errNotFound.Error() != "server not found" {
		t.Fatal("idioma inglês não aplicado")
	}
}

func TestClampOficial(t *testing.T) {
	dir := t.TempDir()
	sv := testServer("A", dir, 7777)
	cfg := sv.ConfigDir()
	if err := os.MkdirAll(cfg, 0o755); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sv.LaunchArgs()[0], "ClampItemStats") {
		t.Fatal("clamp não deveria estar ligado")
	}
	gus := ParseIni("")
	gus.Set(secServer, clampKey, "True")
	if err := os.WriteFile(filepath.Join(cfg, "GameUserSettings.ini"), []byte(gus.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(sv.LaunchArgs()[0], "?ClampItemStats=True") {
		t.Fatalf("faltou ?ClampItemStats=True: %s", sv.LaunchArgs()[0])
	}
	g := ParseIni("")
	applyOfficialClamps(g, true)
	if v, _ := g.Get(secMode, "ItemStatClamps[1]"); v != "19800" {
		t.Fatal("ItemStatClamps[1] não gravado")
	}
	if v, _ := g.Get(secMode, "ItemStatClamps[3]"); v != "19800" {
		t.Fatal("ItemStatClamps[3] não gravado")
	}
	applyOfficialClamps(g, false)
	if _, ok := g.Get(secMode, "ItemStatClamps[1]"); ok {
		t.Fatal("ItemStatClamps não removido")
	}
}
