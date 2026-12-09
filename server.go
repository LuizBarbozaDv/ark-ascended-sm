package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Server são os metadados de um servidor no painel. As configurações do jogo
// em si ficam nos INIs (GameUserSettings.ini / Game.ini), a fonte da verdade.
type Server struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Game           string    `json:"game"` // ASA | ASE
	InstallDir     string    `json:"installDir"`
	Map            string    `json:"map"`
	SessionName    string    `json:"sessionName"`
	Port           int       `json:"port"`
	QueryPort      int       `json:"queryPort"`
	RCONPort       int       `json:"rconPort"`
	MaxPlayers     int       `json:"maxPlayers"`
	ServerPassword string    `json:"serverPassword"`
	AdminPassword  string    `json:"adminPassword"`
	Mods           string    `json:"mods"`
	ClusterID      string    `json:"clusterId"`
	ExtraArgs      string    `json:"extraArgs"`
	BattlEye       bool      `json:"battlEye"`
	AutoRestart    bool      `json:"autoRestart"`
	HideConsole    bool      `json:"hideConsole"` // inicia sem a janela de console do ARK
	Crossplay      bool      `json:"crossplay"`   // aceita jogadores de Xbox e PlayStation (-ServerPlatform=ALL)
	ClusterDir     string    `json:"clusterDir"`  // pasta compartilhada do cluster (vem da tabela clusters; não é gravada em servers)
	CreatedAt      time.Time `json:"createdAt"`
}

type PanelConfig struct {
	SteamCMDPath  string `json:"steamcmdPath"`
	Language      string `json:"language"` // "pt-BR" ou "en"
	CurseForgeKey string `json:"curseforgeKey"`
	Theme         string `json:"theme"` // "light", "dark" ou "system"
}

var errNotFound error = notFoundError{}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// --- validação ---

var (
	reMap  = regexp.MustCompile(`^[A-Za-z0-9_\-]+$`)
	reMods = regexp.MustCompile(`[0-9]+`)
	reSafe = regexp.MustCompile(`^[^?"\s]*$`)
)

// O painel é só para ARK: Survival Ascended (ASA).
const (
	gameASA    = "ASA"
	steamAppID = "2430930"
	defaultMap = "TheIsland_WP"
)

func (sv *Server) normalize() error {
	sv.Name = strings.TrimSpace(sv.Name)
	sv.Game = gameASA
	sv.QueryPort = 0
	sv.InstallDir = strings.Trim(strings.TrimSpace(sv.InstallDir), `"`)
	if sv.InstallDir == "" {
		sv.InstallDir = DefaultInstallDir(sv.Name)
	}
	sv.InstallDir = filepath.Clean(sv.InstallDir)
	sv.Map = strings.TrimSpace(sv.Map)
	sv.SessionName = strings.TrimSpace(sv.SessionName)
	sv.ClusterID = strings.TrimSpace(sv.ClusterID)
	sv.ExtraArgs = strings.TrimSpace(sv.ExtraArgs)

	if sv.Name == "" {
		return errors.New(L("o nome é obrigatório", "name is required"))
	}
	if sv.InstallDir == "." || !filepath.IsAbs(sv.InstallDir) {
		return errors.New(L("informe o caminho completo da pasta de instalação (ex: C:\\ArkServers\\ilha1)", "enter the full path of the install folder (e.g. C:\\ARKServers\\island1)"))
	}
	if sv.Map == "" {
		sv.Map = defaultMap
	}
	if !reMap.MatchString(sv.Map) {
		return errors.New(L("nome de mapa inválido", "invalid map name"))
	}
	if sv.SessionName == "" {
		sv.SessionName = sv.Name
	}
	if sv.MaxPlayers == 0 {
		sv.MaxPlayers = 70
	}
	if sv.MaxPlayers < 1 || sv.MaxPlayers > 255 {
		return errors.New(L("máximo de jogadores deve ficar entre 1 e 255", "max players must be between 1 and 255"))
	}
	for name, p := range map[string]int{L("porta do jogo", "game port"): sv.Port, L("porta RCON", "RCON port"): sv.RCONPort} {
		if p < 1 || p > 65535 {
			return fmt.Errorf(L("%s inválida", "invalid %s"), name)
		}
	}
	if sv.RCONPort == sv.Port || sv.RCONPort == sv.Port+1 {
		return errors.New(L("a porta RCON não pode ser igual à porta do jogo nem à seguinte", "the RCON port can't be the game port or the one after it"))
	}
	if !reSafe.MatchString(sv.ServerPassword) || !reSafe.MatchString(sv.AdminPassword) || !reSafe.MatchString(sv.ClusterID) {
		return errors.New(L("senhas e cluster ID não podem ter espaços, aspas ou '?'", "passwords and cluster ID can't contain spaces, quotes or '?'"))
	}
	sv.Mods = strings.Join(reMods.FindAllString(sv.Mods, -1), ",")
	return nil
}

// InstallRoot é a pasta padrão dos servidores: C:\ARKServers (no disco do Windows).
func InstallRoot() string {
	drive := os.Getenv("SystemDrive")
	if drive == "" {
		drive = "C:"
	}
	return drive + `\ARKServers`
}

var reBadPathChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]+`)

// DefaultInstallDir sugere a pasta de um servidor a partir do nome:
// "Barboza - The Center" → C:\ARKServers\Barboza_-_The_Center
func DefaultInstallDir(name string) string {
	n := reBadPathChars.ReplaceAllString(name, "")
	n = strings.Trim(strings.Join(strings.Fields(n), "_"), ". ")
	if n == "" {
		n = "Servidor"
	}
	return filepath.Join(InstallRoot(), n)
}

// ports: o ASA usa a porta do jogo e a seguinte (UDP), mais a RCON (TCP).
func (sv *Server) ports() []int {
	return []int{sv.Port, sv.Port + 1, sv.RCONPort}
}

// conflictWith verifica se sv usa a mesma pasta ou alguma porta de outro servidor.
func (sv *Server) conflictWith(others []Server) error {
	mine := sv.ports()
	for _, o := range others {
		if o.ID == sv.ID {
			continue
		}
		if strings.EqualFold(filepath.Clean(o.InstallDir), sv.InstallDir) {
			return fmt.Errorf(L("o servidor %q já usa essa pasta de instalação", "server %q already uses this install folder"), o.Name)
		}
		for _, a := range mine {
			for _, b := range o.ports() {
				if a == b {
					return fmt.Errorf(L("a porta %d já é usada pelo servidor %q", "port %d is already used by server %q"), a, o.Name)
				}
			}
		}
	}
	return nil
}

// --- caminhos e linha de comando ---

func (sv *Server) ConfigDir() string {
	return filepath.Join(sv.InstallDir, "ShooterGame", "Saved", "Config", "WindowsServer")
}

func (sv *Server) IniPath(file string) string {
	if file == "game" {
		return filepath.Join(sv.ConfigDir(), "Game.ini")
	}
	return filepath.Join(sv.ConfigDir(), "GameUserSettings.ini")
}

func (sv *Server) ExePath() string {
	return filepath.Join(sv.InstallDir, "ShooterGame", "Binaries", "Win64", "ArkAscendedServer.exe")
}

func (sv *Server) SteamAppID() string { return steamAppID }

// Installed diz se os arquivos do servidor já estão na pasta.
func (sv *Server) Installed() bool {
	_, err := os.Stat(sv.ExePath())
	return err == nil
}

// LaunchArgs monta os argumentos de inicialização. Nome da sessão e senhas
// ficam no GameUserSettings.ini (evita problemas com espaços na linha de comando).
func (sv *Server) LaunchArgs() []string {
	args := []string{
		fmt.Sprintf("%s?listen?Port=%d?RCONEnabled=True?RCONPort=%d%s", sv.Map, sv.Port, sv.RCONPort, sv.clampArg()),
		fmt.Sprintf("-WinLiveMaxPlayers=%d", sv.MaxPlayers),
	}
	if sv.Mods != "" {
		args = append(args, "-mods="+sv.Mods)
	}
	if !sv.BattlEye {
		args = append(args, "-NoBattlEye")
	}
	if sv.Crossplay && !hasDashArg(sv.ExtraArgs, "serverplatform") {
		args = append(args, "-ServerPlatform=ALL")
	}
	if sv.ClusterID != "" {
		args = append(args, "-clusterid="+sv.ClusterID)
		if sv.ClusterDir != "" {
			// pasta comum onde os servidores do cluster guardam os uploads (personagens, dinos, itens)
			args = append(args, "-ClusterDirOverride="+sv.ClusterDir)
		}
	}
	if !sv.HideConsole {
		// -log mostra o log na janela de console. O ASA cria essa janela mesmo sem -log;
		// com HideConsole o painel a esconde depois do início (keepConsoleHidden).
		args = append(args, "-log")
	}
	return append(args, strings.Fields(sv.ExtraArgs)...)
}

func (sv *Server) CommandLine() string {
	parts := []string{quoteArg(sv.ExePath())}
	for _, a := range sv.LaunchArgs() {
		parts = append(parts, quoteArg(a))
	}
	return strings.Join(parts, " ")
}

func quoteArg(a string) string {
	if strings.ContainsAny(a, " \t") {
		return `"` + a + `"`
	}
	return a
}

// SyncIni grava no GameUserSettings.ini os campos que o painel controla
// pelo formulário principal (nome da sessão, senhas, RCON, jogadores).
func (sv *Server) SyncIni() error {
	path := sv.IniPath("gus")
	f, err := readIniFile(path)
	if err != nil {
		return err
	}
	f.Set("SessionSettings", "SessionName", sv.SessionName)
	f.Set("SessionSettings", "Port", fmt.Sprint(sv.Port))
	f.Set("ServerSettings", "ServerPassword", sv.ServerPassword)
	f.Set("ServerSettings", "ServerAdminPassword", sv.AdminPassword)
	f.Set("ServerSettings", "RCONEnabled", "True")
	f.Set("ServerSettings", "RCONPort", fmt.Sprint(sv.RCONPort))
	f.Set("/Script/Engine.GameSession", "MaxPlayers", fmt.Sprint(sv.MaxPlayers))
	return writeTextFile(path, f.String())
}

// ReadExisting monta um rascunho de servidor a partir de uma instalação
// do ASA que já existe, lendo o GameUserSettings.ini dela.
func ReadExisting(dir string) (Server, error) {
	sv := Server{Game: gameASA, InstallDir: filepath.Clean(strings.Trim(strings.TrimSpace(dir), `"`)), Map: defaultMap,
		Port: 7777, RCONPort: 27020, MaxPlayers: 70}
	if !sv.Installed() {
		return sv, fmt.Errorf(L("essa pasta não parece uma instalação do ARK: Survival Ascended (não achei %s)", "this folder doesn't look like an ARK: Survival Ascended install (%s not found)"), sv.ExePath())
	}
	f, err := readIniFile(sv.IniPath("gus"))
	if err != nil {
		return sv, err
	}
	str := func(sec, key string) string { v, _ := f.Get(sec, key); return v }
	num := func(sec, key string, def int) int {
		if n, err := strconv.Atoi(str(sec, key)); err == nil && n > 0 {
			return n
		}
		return def
	}
	sv.SessionName = str("SessionSettings", "SessionName")
	sv.Port = num("SessionSettings", "Port", sv.Port)
	sv.RCONPort = num("ServerSettings", "RCONPort", sv.RCONPort)
	sv.MaxPlayers = num("/Script/Engine.GameSession", "MaxPlayers", sv.MaxPlayers)
	sv.ServerPassword = str("ServerSettings", "ServerPassword")
	sv.AdminPassword = str("ServerSettings", "ServerAdminPassword")
	// mapa, portas, mods e cluster vêm da linha de comando: script de início ou, sem ele, os saves
	if _, line := findLaunchScript(sv.InstallDir); line != "" {
		li := parseLaunchLine(line)
		sv.Map = li.Map
		if li.SessionName != "" {
			sv.SessionName = li.SessionName
		}
		if li.Port > 0 {
			sv.Port = li.Port
		}
		if li.RCONPort > 0 {
			sv.RCONPort = li.RCONPort
		}
		if li.MaxPlayers > 0 {
			sv.MaxPlayers = li.MaxPlayers
		}
		sv.Mods, sv.ClusterID = li.Mods, li.ClusterID
		sv.BattlEye = !li.NoBattlEye
		sv.Crossplay = li.Crossplay
		sv.ExtraArgs = strings.Join(li.Extra, " ")
	} else if m := mapFromSaves(sv.InstallDir); m != "" {
		sv.Map = m
	}
	sv.Name = sv.SessionName
	if sv.Name == "" {
		sv.Name = filepath.Base(sv.InstallDir)
	}
	return sv, nil
}

// hasDashArg diz se os argumentos extras já têm -<name> (com ou sem =valor).
func hasDashArg(extra, name string) bool {
	for _, f := range strings.Fields(extra) {
		k := strings.ToLower(strings.TrimLeft(f, "-"))
		if i := strings.IndexByte(k, '='); i >= 0 {
			k = k[:i]
		}
		if strings.HasPrefix(f, "-") && k == name {
			return true
		}
	}
	return false
}

// crossplayPlatform diz se um valor de -ServerPlatform abre o servidor para consoles.
// PC sozinho é o padrão do ASA; ALL ou qualquer lista com XSX/PS5 é crossplay.
func crossplayPlatform(v string) bool {
	return !strings.EqualFold(strings.Trim(v, `"`), "PC")
}

// splitCrossplayArgs tira -ServerPlatform=... e -crossplay dos argumentos extras.
// Devolve o resto, se o crossplay estava ligado e se achou algum dos dois.
func splitCrossplayArgs(extra string) (rest string, on, found bool) {
	var keep []string
	for _, f := range strings.Fields(extra) {
		k, v, _ := strings.Cut(strings.TrimLeft(f, "-"), "=")
		switch {
		case strings.HasPrefix(f, "-") && strings.EqualFold(k, "serverplatform"):
			found, on = true, on || crossplayPlatform(v)
		case strings.HasPrefix(f, "-") && strings.EqualFold(k, "crossplay"):
			found, on = true, true
		default:
			keep = append(keep, f)
		}
	}
	return strings.Join(keep, " "), on, found
}
