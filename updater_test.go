package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"0.4.0", "0.3.0", true},
		{"v0.10.0", "0.9.9", true},
		{"1.0", "0.9.9", true},
		{"0.3.0", "0.3.0", false},
		{"0.2.9", "0.3.0", false},
		{"0.4.0", "dev", false},
		{"0.4.0-beta", "0.3.0", true},
		{"lixo", "0.3.0", false},
	}
	for _, c := range cases {
		if got := newerVersion(c.a, c.b); got != c.want {
			t.Errorf("newerVersion(%q, %q) = %v", c.a, c.b, got)
		}
	}
}

func TestCheckResult(t *testing.T) {
	rel := ghRelease{TagName: "v0.4.0"}
	rel.Assets = append(rel.Assets, struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
		URL  string `json:"browser_download_url"`
	}{Name: "ark-ascended-sm.exe", URL: "https://x/ark-ascended-sm.exe"})
	if u := checkResult(rel, "0.3.0"); !u.Available || u.Latest != "0.4.0" {
		t.Fatalf("esperava versão nova: %+v", u)
	}
	if u := checkResult(rel, "dev"); u.Available || !u.Dev {
		t.Fatalf("build local não deve se atualizar: %+v", u)
	}
	rel.Assets = nil
	if u := checkResult(rel, "0.3.0"); u.Available {
		t.Fatal("Release sem o exe não deve ser oferecida")
	}
}

func TestReplaceExe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bom.exe" {
			w.Write([]byte("MZ-novo"))
			return
		}
		w.Write([]byte("<html>nao e exe</html>"))
	}))
	defer srv.Close()
	exe := filepath.Join(t.TempDir(), "ark-ascended-sm.exe")
	os.WriteFile(exe, []byte("MZ-antigo"), 0o755)

	if err := replaceExe(exe, srv.URL+"/ruim.exe"); err == nil {
		t.Fatal("arquivo que não é exe deveria ser recusado")
	}
	if b, _ := os.ReadFile(exe); string(b) != "MZ-antigo" {
		t.Fatalf("download ruim mexeu no exe: %q", b)
	}
	if err := replaceExe(exe, srv.URL+"/bom.exe"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "MZ-novo" {
		t.Fatalf("exe = %q", b)
	}
	if b, _ := os.ReadFile(exe + ".old"); string(b) != "MZ-antigo" {
		t.Fatalf("exe.old = %q", b)
	}
}
