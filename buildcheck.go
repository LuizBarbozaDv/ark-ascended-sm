package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Versão do servidor: a instalada vem do appmanifest da pasta; a mais nova vem do
// SteamCMD (app_info_print). O ARK só mostra na busca os servidores na mesma versão
// do jogo, então um servidor desatualizado "some" depois de cada patch.

const buildCheckEvery = 30 * time.Minute

type buildCache struct {
	mu      sync.Mutex
	latest  map[string]string // App ID -> buildid público
	checked time.Time
	running bool
}

// installedBuild lê o buildid do appmanifest que o SteamCMD grava na pasta do servidor.
func installedBuild(installDir, appID string) string {
	f, err := os.Open(filepath.Join(installDir, "steamapps", "appmanifest_"+appID+".acf"))
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if m := acfBuildID.FindStringSubmatch(sc.Text()); m != nil {
			return m[1]
		}
	}
	return ""
}

var (
	acfBuildID  = regexp.MustCompile(`^\s*"buildid"\s+"(\d+)"`)
	publicBuild = regexp.MustCompile(`(?s)"branches"\s*\{\s*"public"\s*\{[^}]*?"buildid"\s+"(\d+)"`)
)

// parsePublicBuild acha o buildid do branch público na saída do app_info_print.
func parsePublicBuild(out string) string {
	if m := publicBuild.FindStringSubmatch(out); m != nil {
		return m[1]
	}
	return ""
}

// latestBuild devolve a última versão pública conhecida (pode ser "" se ainda não checou).
func (a *App) latestBuild(appID string) string {
	a.builds.mu.Lock()
	defer a.builds.mu.Unlock()
	return a.builds.latest[appID]
}

// refreshLatestBuild pergunta ao SteamCMD a versão mais nova. Não roda junto com uma
// instalação (dois SteamCMD na mesma pasta brigam).
func (a *App) refreshLatestBuild() {
	if !steamcmdMu.TryLock() { // uma instalação está usando o SteamCMD; checa na próxima vez
		return
	}
	defer steamcmdMu.Unlock()
	a.builds.mu.Lock()
	if a.builds.running {
		a.builds.mu.Unlock()
		return
	}
	a.builds.running = true
	a.builds.mu.Unlock()
	defer func() {
		a.builds.mu.Lock()
		a.builds.running = false
		a.builds.mu.Unlock()
	}()

	steamcmd, err := a.steamCMD(func(string, ...any) {})
	if err != nil {
		return
	}
	// A primeira chamada às vezes volta sem os dados do app; tenta de novo uma vez.
	for attempt := 0; attempt < 2; attempt++ {
		cmd := exec.Command(steamcmd, "+login", "anonymous", "+app_info_update", "1",
			"+app_info_print", steamAppID, "+quit")
		cmd.Dir = filepath.Dir(steamcmd)
		hideWindow(cmd)
		out, _ := cmd.CombinedOutput()
		if b := parsePublicBuild(string(out)); b != "" {
			a.builds.mu.Lock()
			if a.builds.latest == nil {
				a.builds.latest = map[string]string{}
			}
			a.builds.latest[steamAppID] = b
			a.builds.checked = time.Now()
			a.builds.mu.Unlock()
			return
		}
	}
}

// watchBuilds checa a versão ao abrir o painel e depois a cada 30 minutos.
func (a *App) watchBuilds() {
	for {
		a.refreshLatestBuild()
		wait := buildCheckEvery
		if a.latestBuild(steamAppID) == "" {
			wait = 2 * time.Minute // não deu para checar (sem internet ou SteamCMD ocupado)
		}
		time.Sleep(wait)
	}
}

// outdated diz se a versão instalada é diferente da pública mais nova.
func (a *App) outdated(sv Server) (installed, latest string, out bool) {
	installed = installedBuild(sv.InstallDir, sv.SteamAppID())
	latest = a.latestBuild(sv.SteamAppID())
	return installed, latest, installed != "" && latest != "" && !strings.EqualFold(installed, latest)
}

// CheckServerBuilds força uma checagem agora (botão na interface).
func (a *App) CheckServerBuilds() { a.refreshLatestBuild() }
