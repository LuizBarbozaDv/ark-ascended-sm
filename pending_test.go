package main

import (
	"os"
	"strings"
	"testing"
)

func TestSalvarComServidorRodando(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	sv, err := s.Create(testServer("A", t.TempDir(), 7777))
	if err != nil {
		t.Fatal(err)
	}
	a := NewApp(s)
	id := "gus|ServerSettings|XPMultiplier"
	clamp := "gus|ServerSettings|ClampItemStats"

	// rodando: fica pendente, o INI não muda
	a.mgr.getLocked(sv.ID).state = "running"
	got, err := a.SaveSettings(sv.ID, map[string]string{id: "3", clamp: "true"})
	if err != nil {
		t.Fatal(err)
	}
	if got[id] != "3.0" {
		t.Fatalf("GetSettings deveria mostrar o pendente, veio %q", got[id])
	}
	if p := a.PendingSettings(sv.ID); len(p) != 2 {
		t.Fatalf("pendentes = %v", p)
	}
	if b, _ := os.ReadFile(sv.IniPath("gus")); strings.Contains(string(b), "XPMultiplier") {
		t.Fatal("não devia gravar o INI com o servidor rodando")
	}
	if v := a.view(sv); v.Pending != 2 {
		t.Fatalf("view.Pending = %d", v.Pending)
	}

	// segunda alteração se junta à primeira
	if _, err := a.SaveSettings(sv.ID, map[string]string{id: "5"}); err != nil {
		t.Fatal(err)
	}

	// parou: aplica tudo e limpa
	a.mgr.getLocked(sv.ID).state = "stopped"
	if err := applyPending(s, sv, a.mgr.Log(sv.ID)); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(sv.IniPath("gus"))
	if !strings.Contains(string(b), "XPMultiplier=5.0") || !strings.Contains(string(b), "ClampItemStats=True") {
		t.Fatalf("GUS sem as alterações:\n%s", b)
	}
	if g, _ := os.ReadFile(sv.IniPath("game")); !strings.Contains(string(g), "ItemStatClamps") {
		t.Fatal("Game.ini sem os clamps oficiais")
	}
	if p := a.PendingSettings(sv.ID); len(p) != 0 {
		t.Fatalf("pendentes deviam sumir: %v", p)
	}

	// parado: grava direto
	if _, err := a.SaveSettings(sv.ID, map[string]string{id: ""}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(sv.IniPath("gus")); strings.Contains(string(b), "XPMultiplier") {
		t.Fatal("devia apagar a chave do INI")
	}
}
