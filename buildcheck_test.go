package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParsePublicBuild(t *testing.T) {
	out := `"2430930"
{
	"depots"
	{
		"branches"
		{
			"public"
			{
				"buildid"		"27306884"
				"timeupdated"		"1796962136"
			}
			"public_test_realm"
			{
				"buildid"		"26164521"
			}
		}
	}
}`
	if b := parsePublicBuild(out); b != "27306884" {
		t.Fatalf("buildid = %q", b)
	}
	if b := parsePublicBuild("Unloading Steam API...OK"); b != "" {
		t.Fatalf("sem dados deveria dar vazio, deu %q", b)
	}
}

func TestInstalledBuild(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "steamapps"), 0o755)
	acf := "\"AppState\"\n{\n\t\"appid\"\t\t\"2430930\"\n\t\"buildid\"\t\t\"26918547\"\n\t\"TargetBuildID\"\t\t\"26918547\"\n}\n"
	os.WriteFile(filepath.Join(dir, "steamapps", "appmanifest_2430930.acf"), []byte(acf), 0o644)
	if b := installedBuild(dir, "2430930"); b != "26918547" {
		t.Fatalf("installedBuild = %q", b)
	}
	if b := installedBuild(t.TempDir(), "2430930"); b != "" {
		t.Fatalf("sem manifest deveria dar vazio, deu %q", b)
	}
}

func TestOutdated(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "steamapps"), 0o755)
	os.WriteFile(filepath.Join(dir, "steamapps", "appmanifest_2430930.acf"), []byte("\"buildid\"\t\t\"1\"\n"), 0o644)
	a := &App{}
	sv := Server{InstallDir: dir}
	if _, _, out := a.outdated(sv); out {
		t.Fatal("sem versão da Steam conhecida não pode dizer que está desatualizado")
	}
	a.builds.latest = map[string]string{steamAppID: "2"}
	if _, _, out := a.outdated(sv); !out {
		t.Fatal("deveria estar desatualizado")
	}
	a.builds.latest[steamAppID] = "1"
	if _, _, out := a.outdated(sv); out {
		t.Fatal("mesma versão não é desatualizado")
	}
}
