package main

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func zipWith(t *testing.T, name, body string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte(body))
	zw.Close()
	return buf.Bytes()
}

func TestDownloadSteamCMD(t *testing.T) {
	good := zipWith(t, "steamcmd.exe", "MZ-fake")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok.zip":
			w.Write(good)
		case "/empty.zip":
			w.Write(zipWith(t, "leia-me.txt", "x"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dest := filepath.Join(t.TempDir(), "steamcmd", "steamcmd.exe")
	if err := downloadSteamCMD(srv.URL+"/ok.zip", dest); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dest); string(b) != "MZ-fake" {
		t.Fatalf("conteúdo extraído = %q", b)
	}
	if err := downloadSteamCMD(srv.URL+"/empty.zip", dest+"2"); err == nil {
		t.Fatal("zip sem steamcmd.exe deveria falhar")
	}
	if err := downloadSteamCMD(srv.URL+"/nada", dest+"3"); err == nil {
		t.Fatal("404 deveria falhar")
	}
}

func TestSteamCMDPrefersConfigured(t *testing.T) {
	dir := t.TempDir()
	st, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	a := &App{store: st}
	custom := filepath.Join(dir, "meu", "steamcmd.exe")
	os.MkdirAll(filepath.Dir(custom), 0o755)
	os.WriteFile(custom, []byte("x"), 0o644)
	st.SetConfig(PanelConfig{SteamCMDPath: custom})
	if p, err := a.steamCMD(func(string, ...any) {}); err != nil || p != custom {
		t.Fatalf("steamCMD = %q, %v", p, err)
	}
	// caminho configurado que não existe mais: usa o já baixado na pasta de dados (sem rede)
	os.Remove(custom)
	managed := managedSteamCMD(dir)
	os.MkdirAll(filepath.Dir(managed), 0o755)
	os.WriteFile(managed, []byte("x"), 0o644)
	if p, err := a.steamCMD(func(string, ...any) {}); err != nil || p != managed {
		t.Fatalf("steamCMD = %q, %v", p, err)
	}
}

func TestIsSteamCMDRelaunch(t *testing.T) {
	if !isSteamCMDRelaunch("[----] Update complete, launching...") {
		t.Fatal("não reconheceu o reinício do SteamCMD")
	}
	if isSteamCMDRelaunch("Success! App '2430930' fully installed.") {
		t.Fatal("reconheceu uma linha comum como reinício")
	}
}

func TestIsStaleManifestError(t *testing.T) {
	if !isStaleManifestError("Error! App '2430930' state is 0x6 after update job.") {
		t.Fatal("não reconheceu o erro 0x6")
	}
	if isStaleManifestError("Error! App '2430930' state is 0x202 after update job.") {
		t.Fatal("0x202 (falta de espaço) não é o mesmo caso")
	}
}

func TestSetAsideManifest(t *testing.T) {
	dir := t.TempDir()
	sv := Server{InstallDir: dir}
	os.MkdirAll(filepath.Join(dir, "steamapps"), 0o755)
	p := filepath.Join(dir, "steamapps", "appmanifest_"+steamAppID+".acf")
	os.WriteFile(p, []byte("novo"), 0o644)
	os.WriteFile(p+".antigo", []byte("velho"), 0o644)
	if err := setAsideManifest(sv); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("o appmanifest deveria ter saído do lugar")
	}
	if b, _ := os.ReadFile(p + ".antigo"); string(b) != "novo" {
		t.Fatalf(".antigo = %q", b)
	}
	if err := setAsideManifest(sv); err == nil {
		t.Fatal("sem appmanifest deveria dar erro")
	}
}
