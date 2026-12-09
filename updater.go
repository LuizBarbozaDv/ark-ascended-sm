package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// appVersion é gravada no build da Release (-ldflags "-X main.appVersion=0.4.0").
// Um build local fica "dev" e não se atualiza sozinho.
var appVersion = "dev"

const (
	releasesLatestAPI = "https://api.github.com/repos/LuizBarbozaDv/ark-ascended-sm/releases/latest"
	releaseAssetName  = "ark-ascended-sm.exe"
	updatedFromEnv    = "ARKSM_UPDATED_FROM" // PID do painel antigo, para o novo esperar ele fechar
)

// AppUpdate é o resultado da checagem de versão nova no GitHub.
type AppUpdate struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"available"`
	Dev       bool   `json:"dev"` // build local: compara, mas não troca o exe sozinho
	PageURL   string `json:"pageUrl"`
	Notes     string `json:"notes"`
}

type ghRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
	Draft   bool   `json:"draft"`
	Assets  []struct {
		Name string `json:"name"`
		Size int64  `json:"size"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

var updateClient = &http.Client{Timeout: 10 * time.Minute}

func (a *App) AppVersion() string { return appVersion }

func fetchLatestRelease(api string) (ghRelease, error) {
	var rel ghRelease
	req, err := http.NewRequest(http.MethodGet, api, nil)
	if err != nil {
		return rel, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ark-ascended-sm")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return rel, fmt.Errorf(L("consultando o GitHub: %w", "checking GitHub: %w"), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return rel, fmt.Errorf(L("consultando o GitHub: resposta %s", "checking GitHub: response %s"), resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel); err != nil {
		return rel, fmt.Errorf(L("lendo a resposta do GitHub: %w", "reading GitHub's response: %w"), err)
	}
	return rel, nil
}

// CheckAppUpdate procura uma Release mais nova que a versão deste exe.
func (a *App) CheckAppUpdate() (AppUpdate, error) {
	rel, err := fetchLatestRelease(releasesLatestAPI)
	if err != nil {
		return AppUpdate{Current: appVersion}, err
	}
	return checkResult(rel, appVersion), nil
}

func checkResult(rel ghRelease, current string) AppUpdate {
	latest := strings.TrimPrefix(rel.TagName, "v")
	u := AppUpdate{Current: current, Latest: latest, PageURL: rel.HTMLURL, Notes: rel.Body, Dev: current == "dev"}
	u.Available = !rel.Draft && !u.Dev && newerVersion(latest, current) && releaseAsset(rel) != ""
	return u
}

func releaseAsset(rel ghRelease) string {
	for _, as := range rel.Assets {
		if strings.EqualFold(as.Name, releaseAssetName) {
			return as.URL
		}
	}
	return ""
}

// newerVersion diz se a é maior que b, comparando X.Y.Z numericamente.
func newerVersion(a, b string) bool {
	pa, okA := parseVersion(a)
	pb, okB := parseVersion(b)
	if !okA || !okB {
		return false
	}
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// InstallAppUpdate baixa o exe da Release mais nova, troca o exe atual por ele, abre
// o novo e fecha este. Servidores rodando continuam; o painel novo volta a controlá-los.
func (a *App) InstallAppUpdate() error {
	if appVersion == "dev" {
		return errors.New(L("este é um build local; baixe a versão nova pela página de Releases",
			"this is a local build; download the new version from the Releases page"))
	}
	for _, sv := range a.store.List() {
		if st := a.mgr.Status(sv.ID).State; st == "updating" || st == "stopping" {
			return fmt.Errorf(L("espere %s terminar (%s) antes de atualizar o painel", "wait for %s to finish (%s) before updating the panel"), sv.Name, stateName(st))
		}
	}
	rel, err := fetchLatestRelease(releasesLatestAPI)
	if err != nil {
		return err
	}
	if !checkResult(rel, appVersion).Available {
		return errors.New(L("não há versão nova", "there is no new version"))
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	if err := replaceExe(exe, releaseAsset(rel)); err != nil {
		return err
	}
	cmd := exec.Command(exe)
	cmd.Dir = filepath.Dir(exe)
	cmd.Env = append(os.Environ(), fmt.Sprintf("%s=%d", updatedFromEnv, os.Getpid()))
	if err := cmd.Start(); err != nil {
		// volta o exe antigo para o painel continuar abrindo
		_ = os.Rename(exe, exe+".new")
		_ = os.Rename(exe+".old", exe)
		return fmt.Errorf(L("abrindo a versão nova: %w", "starting the new version: %w"), err)
	}
	a.quitting = true
	go func() {
		time.Sleep(300 * time.Millisecond) // deixa a resposta chegar à interface
		runtime.Quit(a.ctx)
	}()
	return nil
}

// replaceExe baixa url para exe.new e troca: exe vira exe.old (o Windows deixa renomear
// um exe em uso, mas não apagar) e exe.new vira exe.
func replaceExe(exe, url string) error {
	tmp, old := exe+".new", exe+".old"
	if err := downloadExe(url, tmp); err != nil {
		os.Remove(tmp)
		return err
	}
	os.Remove(old)
	if err := os.Rename(exe, old); err != nil {
		os.Remove(tmp)
		return fmt.Errorf(L("não consegui trocar o executável (a pasta permite gravar?): %w",
			"could not replace the executable (is the folder writable?): %w"), err)
	}
	if err := os.Rename(tmp, exe); err != nil {
		_ = os.Rename(old, exe)
		os.Remove(tmp)
		return err
	}
	return nil
}

func downloadExe(url, dest string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "ark-ascended-sm")
	resp, err := updateClient.Do(req)
	if err != nil {
		return fmt.Errorf(L("baixando a versão nova: %w", "downloading the new version: %w"), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf(L("baixando a versão nova: resposta %s", "downloading the new version: response %s"), resp.Status)
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	const maxExe = 300 << 20
	n, err := io.Copy(f, io.LimitReader(resp.Body, maxExe+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf(L("baixando a versão nova: %w", "downloading the new version: %w"), err)
	}
	if n > maxExe || (resp.ContentLength > 0 && n != resp.ContentLength) {
		return errors.New(L("o download da versão nova veio incompleto", "the new version download is incomplete"))
	}
	head := make([]byte, 2)
	if g, err := os.Open(dest); err == nil {
		_, _ = io.ReadFull(g, head)
		g.Close()
	}
	if string(head) != "MZ" {
		return errors.New(L("o arquivo baixado não é um executável do Windows", "the downloaded file is not a Windows executable"))
	}
	return nil
}

// afterSelfUpdate roda no início do main: se este exe acabou de ser aberto pelo painel
// antigo, espera aquele processo fechar (por causa do bloqueio de instância única) e
// apaga o exe antigo.
func afterSelfUpdate() {
	pid, _ := strconv.Atoi(os.Getenv(updatedFromEnv))
	os.Unsetenv(updatedFromEnv)
	if pid > 0 {
		if p, err := os.FindProcess(pid); err == nil {
			done := make(chan struct{})
			go func() { _, _ = p.Wait(); close(done) }()
			select {
			case <-done:
			case <-time.After(30 * time.Second):
			}
		}
	}
	if exe, err := os.Executable(); err == nil {
		_ = os.Remove(exe + ".old")
	}
}
