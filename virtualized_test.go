package main

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestImportaBancoVirtualizado(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	a, err := OpenStore(src)
	if err != nil {
		t.Fatal(err)
	}
	sv := testServer("Barboza", `C:\ark\barboza`, 7777)
	sv.HideConsole, sv.Mods = true, "928708"
	created, err := a.Create(sv)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.SetConfig(PanelConfig{SteamCMDPath: `C:\steamcmd\steamcmd.exe`}); err != nil {
		t.Fatal(err)
	}
	a.Close()

	b, err := OpenStore(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if _, err := b.Create(testServer("Outro", `C:\ark\outro`, 7801)); err != nil {
		t.Fatal(err)
	}
	n, err := b.importOtherDB(filepath.Join(src, "panel.db"))
	if err != nil || n != 1 {
		t.Fatalf("importou %d, err %v", n, err)
	}
	got, ok := b.Get(created.ID)
	if !ok || got.Name != "Barboza" || got.Mods != "928708" || !got.HideConsole || got.RCONPort != created.RCONPort {
		t.Fatalf("servidor importado errado: %+v", got)
	}
	if b.Config().SteamCMDPath != `C:\steamcmd\steamcmd.exe` {
		t.Fatal("config não importada")
	}
	if n, _ := b.importOtherDB(filepath.Join(src, "panel.db")); n != 0 {
		t.Fatal("não deveria duplicar")
	}
	if _, err := b.importOtherDB(filepath.Join(dst, "panel.db")); !errors.Is(err, errSameDB) {
		t.Fatalf("deveria reconhecer o próprio banco: %v", err)
	}
}
