package main

import (
	"path/filepath"
	"testing"
)

func TestDefaultInstallDir(t *testing.T) {
	t.Setenv("SystemDrive", "C:")
	cases := map[string]string{
		"Barboza - The Center": `C:\ARKServers\Barboza_-_The_Center`,
		"  Ilha   PvE  ":       `C:\ARKServers\Ilha_PvE`,
		`Meu: "Server"?`:       `C:\ARKServers\Meu_Server`,
		"":                     `C:\ARKServers\Servidor`,
		"...":                  `C:\ARKServers\Servidor`,
	}
	for name, want := range cases {
		if got := DefaultInstallDir(name); got != filepath.Clean(want) {
			t.Errorf("DefaultInstallDir(%q) = %q, esperado %q", name, got, want)
		}
	}
}

func TestNormalizeUsesDefaultInstallDir(t *testing.T) {
	t.Setenv("SystemDrive", "C:")
	sv := Server{Name: "Nova Ilha", Port: 7777, RCONPort: 27020}
	if err := sv.normalize(); err != nil {
		t.Fatal(err)
	}
	if sv.InstallDir != `C:\ARKServers\Nova_Ilha` {
		t.Fatalf("InstallDir = %q", sv.InstallDir)
	}
}
