package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// linha no formato do .bat gerado pelo ARK ASA Server Manager
const batASM = `@echo off
:: Auto-generated launch script by ARK ASA Server Manager
cd /d "C:\ARKServers\Teste\ShooterGame\Binaries\Win64"
"C:\ARKServers\Teste\ShooterGame\Binaries\Win64\ArkAscendedServer.exe" ScorchedEarth_WP?listen?SessionName="Molestados no Nordeste"?Port=7778?QueryPort=27016?RCONPort=32332?RCONEnabled=True?MaxPlayers=4 -log -servergamelog -WinLiveMaxPlayers=4 -Port=7778 -QueryPort=27016 -RCONPort=32332 -mods=928708,947033 -CurseForgeApiKey=$2a$10$segredo -ServerPlatform=ALL -crossplay -PreventHibernation
pause
`

func fakeInstall(t *testing.T) string {
	dir := t.TempDir()
	sv := Server{InstallDir: dir}
	if err := os.MkdirAll(filepath.Dir(sv.ExePath()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sv.ExePath(), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestImportFromBat(t *testing.T) {
	dir := fakeInstall(t)
	if err := os.WriteFile(filepath.Join(dir, "start_server.bat"), []byte(batASM), 0o644); err != nil {
		t.Fatal(err)
	}
	sv, err := ReadExisting(dir)
	if err != nil {
		t.Fatal(err)
	}
	if sv.Map != "ScorchedEarth_WP" || sv.SessionName != "Molestados no Nordeste" || sv.Port != 7778 ||
		sv.RCONPort != 32332 || sv.MaxPlayers != 4 || sv.Mods != "928708,947033" || !sv.BattlEye {
		t.Fatalf("importado = %+v", sv)
	}
	if sv.ExtraArgs != "-servergamelog -PreventHibernation" || !sv.Crossplay {
		t.Fatalf("args extras = %q, crossplay = %v", sv.ExtraArgs, sv.Crossplay)
	}
}

func TestImportMapFromSaves(t *testing.T) {
	dir := fakeInstall(t)
	saves := filepath.Join(dir, "ShooterGame", "Saved", "SavedArks")
	old := time.Now().Add(-time.Hour)
	for _, m := range []string{"TheIsland_WP", "Astraeos_WP"} {
		_ = os.MkdirAll(filepath.Join(saves, m), 0o755)
		p := filepath.Join(saves, m, m+".ark")
		_ = os.WriteFile(p, []byte("x"), 0o644)
		if m == "TheIsland_WP" {
			_ = os.Chtimes(p, old, old)
		}
	}
	sv, err := ReadExisting(dir)
	if err != nil {
		t.Fatal(err)
	}
	if sv.Map != "Astraeos_WP" {
		t.Fatalf("mapa = %q", sv.Map)
	}
}
