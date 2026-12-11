package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App expõe para a interface (frontend/app.js) os métodos chamados via
// window.go.main.App.<Metodo>(). Um erro retornado vira uma Promise rejeitada.
type App struct {
	ctx      context.Context
	store    *Store
	mgr      *Manager
	quitting bool // fechando para abrir a versão nova: não pergunta nada
	builds   buildCache
}

func NewApp(store *Store) *App {
	setLang(store.Config().Language)
	return &App{store: store, mgr: NewManager(store)}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.adoptRunning()
	go a.ensureDesktopShortcut()
	go a.watchBuilds()
}

// adoptRunning reconhece servidores que continuaram rodando depois que o painel foi
// fechado (ou que foram abertos por fora), para que possam ser parados pelo painel.
func (a *App) adoptRunning() {
	procs := listProcesses("ArkAscendedServer.exe")
	for _, sv := range a.store.List() {
		for _, p := range procs {
			if strings.EqualFold(filepath.Clean(p.Exe), filepath.Clean(sv.ExePath())) {
				_ = a.mgr.Adopt(sv, p.PID, p.Started)
				break
			}
		}
	}
}

// domReadyHook só é usado pelo autoteste (selftest.go, build tag selftest).
var domReadyHook func(*App, context.Context)

func (a *App) domReady(ctx context.Context) {
	if domReadyHook != nil {
		domReadyHook(a, ctx)
	}
}

// focus traz a janela para frente (quando o usuário abre o painel de novo).
func (a *App) focus() {
	if a.ctx == nil {
		return
	}
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}

// beforeClose avisa se ainda há servidores rodando ao fechar a janela.
func (a *App) beforeClose(ctx context.Context) bool {
	if a.quitting {
		return false
	}
	running := 0
	for _, sv := range a.store.List() {
		if a.mgr.Status(sv.ID).State != "stopped" {
			running++
		}
	}
	if running == 0 {
		return false
	}
	res, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type:  runtime.QuestionDialog,
		Title: L("Servidores em execução", "Servers running"),
		Message: fmt.Sprintf(L("%d servidor(es) ainda está(ão) rodando.\n\nEles continuarão rodando depois que o painel fechar "+
			"(os que estão sem janela de console ficam invisíveis). Ao abrir o painel de novo, ele volta a controlá-los.\n\nFechar mesmo assim?",
			"%d server(s) still running.\n\nThey will keep running after the panel closes "+
				"(the ones without a console window become invisible). When you open the panel again, it takes control of them again.\n\nClose anyway?"), running),
		Buttons:       []string{L("Sim", "Yes"), L("Não", "No")},
		DefaultButton: L("Não", "No"),
	})
	return err == nil && res != "Sim" && res != "Yes"
}

type ServerView struct {
	Server
	Status    Status `json:"status"`
	Command   string `json:"command"`
	ConfigDir string `json:"configDir"`
	Installed bool   `json:"installed"`
	Warning   string `json:"warning,omitempty"`
	Pending   int    `json:"pending"` // alterações do Config Editor esperando o servidor parar
	// Versão instalada e a mais nova da Steam; Outdated = precisa atualizar para aparecer na busca.
	Build       string `json:"build"`
	LatestBuild string `json:"latestBuild"`
	Outdated    bool   `json:"outdated"`
}

type IniDoc struct {
	Content string `json:"content"`
	Path    string `json:"path"`
}

func (a *App) view(sv Server) ServerView {
	v := ServerView{Server: sv, Status: a.mgr.Status(sv.ID), Command: sv.CommandLine(), ConfigDir: sv.ConfigDir(),
		Installed: sv.Installed(), Pending: len(a.store.Pending(sv.ID))}
	v.Build, v.LatestBuild, v.Outdated = a.outdated(sv)
	return v
}

// InstallRoot devolve a pasta padrão dos servidores (C:\ARKServers).
func (a *App) InstallRoot() string { return InstallRoot() }

// DefaultInstallDir sugere a pasta de instalação a partir do nome do servidor,
// acrescentando _2, _3... se a pasta já for de outro servidor cadastrado.
func (a *App) DefaultInstallDir(name, selfID string) string {
	base := DefaultInstallDir(name)
	taken := map[string]bool{}
	for _, o := range a.store.List() {
		if o.ID != selfID {
			taken[strings.ToLower(filepath.Clean(o.InstallDir))] = true
		}
	}
	dir := base
	for i := 2; taken[strings.ToLower(dir)]; i++ {
		dir = fmt.Sprintf("%s_%d", base, i)
	}
	return dir
}

// InspectInstall lê uma instalação do ASA que já existe (para importar).
// Não salva nada: devolve um rascunho para o usuário revisar no formulário.
func (a *App) InspectInstall(dir string) (Server, error) {
	sv, err := ReadExisting(dir)
	if err != nil {
		return Server{}, err
	}
	for _, o := range a.store.List() {
		if strings.EqualFold(filepath.Clean(o.InstallDir), sv.InstallDir) {
			return Server{}, fmt.Errorf(L("essa pasta já está cadastrada como %q", "this folder is already registered as %q"), o.Name)
		}
	}
	return sv, nil
}

func (a *App) server(id string) (Server, error) {
	sv, ok := a.store.Get(id)
	if !ok {
		return Server{}, errNotFound
	}
	return sv, nil
}

func (a *App) stopped(id string) (Server, error) {
	sv, err := a.server(id)
	if err != nil {
		return sv, err
	}
	if st := a.mgr.Status(id); st.State != "stopped" {
		return sv, fmt.Errorf(L("o servidor está %s — pare-o antes (o ARK sobrescreve os INIs ao fechar)", "the server is %s — stop it first (ARK overwrites the INIs when it shuts down)"), stateName(st.State))
	}
	return sv, nil
}

// --- painel ---

func (a *App) Schema() []Setting       { return localSchema() }
func (a *App) Packaged() bool          { return runningPackaged() }
func (a *App) ConfigTabs() []ConfigTab { return localTabs() }
func (a *App) GetConfig() PanelConfig  { return a.store.Config() }
func (a *App) SetConfig(c PanelConfig) (PanelConfig, error) {
	if err := a.store.SetConfig(c); err != nil {
		return PanelConfig{}, err
	}
	cfg := a.store.Config()
	setLang(cfg.Language)
	return cfg, nil
}

// PickFolder abre o seletor de pastas do Windows.
func (a *App) PickFolder(title, current string) (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: title, DefaultDirectory: existingDir(current)})
}

// PickFile abre o seletor de arquivos (usado para o steamcmd.exe).
func (a *App) PickFile(title, current string) (string, error) {
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            title,
		Filters:          []runtime.FileFilter{{DisplayName: "Executável (*.exe)", Pattern: "*.exe"}},
		DefaultDirectory: existingDir(current),
	})
}

// OpenFolder abre uma pasta no Explorador de Arquivos.
func (a *App) OpenFolder(path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf(L("a pasta ainda não existe: %s", "the folder does not exist yet: %s"), path)
	}
	return exec.Command("explorer", path).Start()
}

// existingDir devolve a pasta existente mais próxima de p (para abrir o seletor nela).
func existingDir(p string) string {
	for p != "" && p != "." {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		p = parent
	}
	return ""
}

// --- servidores ---

func (a *App) ListServers() []ServerView {
	out := []ServerView{}
	for _, sv := range a.store.List() {
		out = append(out, a.view(sv))
	}
	return out
}

func (a *App) CreateServer(in Server, copyFrom string) (ServerView, error) {
	sv, err := a.store.Create(in)
	if err == nil {
		defer a.adoptRunning() // importou uma pasta cujo servidor já está rodando
	}
	if err != nil {
		return ServerView{}, err
	}
	var warns []string
	// Duplicar: copia os INIs do servidor de origem antes de aplicar os campos do novo.
	if src, ok := a.store.Get(copyFrom); ok {
		for _, f := range []string{"gus", "game"} {
			if _, err := os.Stat(src.IniPath(f)); err == nil {
				if err := copyFile(src.IniPath(f), sv.IniPath(f)); err != nil {
					warns = append(warns, L("falha ao copiar ", "failed to copy ")+f+": "+err.Error())
				}
			}
		}
	}
	if err := sv.SyncIni(); err != nil {
		warns = append(warns, L("falha ao gravar o GameUserSettings.ini: ", "failed to write GameUserSettings.ini: ")+err.Error())
	}
	v := a.view(sv)
	v.Warning = strings.Join(warns, "; ")
	return v, nil
}

func (a *App) UpdateServer(id string, in Server) (ServerView, error) {
	if _, err := a.stopped(id); err != nil {
		return ServerView{}, err
	}
	sv, err := a.store.Update(id, in)
	if err != nil {
		return ServerView{}, err
	}
	v := a.view(sv)
	if err := sv.SyncIni(); err != nil {
		v.Warning = L("salvo, mas falhou ao gravar o GameUserSettings.ini: ", "saved, but writing GameUserSettings.ini failed: ") + err.Error()
	}
	return v, nil
}

func (a *App) DeleteServer(id string) error {
	if _, err := a.stopped(id); err != nil {
		return err
	}
	if err := a.store.Delete(id); err != nil {
		return err
	}
	_ = a.store.SetPending(id, nil)
	a.mgr.Forget(id)
	return nil
}

// --- controle do processo ---

func (a *App) Start(id string) error {
	sv, err := a.server(id)
	if err != nil {
		return err
	}
	// Desatualizado: o jogo não mostraria o servidor na busca. Atualiza e inicia em seguida.
	if installed, latest, out := a.outdated(sv); out && sv.Installed() {
		a.mgr.Log(id).Add(L("Servidor desatualizado (versão %s, a atual é %s). Atualizando antes de iniciar…",
			"Server is outdated (build %s, current is %s). Updating before starting…"), installed, latest)
		return a.mgr.Update(sv, a.steamCMD, func() {
			if cur, ok := a.store.Get(id); ok {
				if err := a.mgr.Start(cur); err != nil {
					a.mgr.Log(id).Add(L("⚠ Falha ao iniciar: %v", "⚠ Failed to start: %v"), err)
				}
			}
		})
	}
	return a.mgr.Start(sv)
}

func (a *App) Stop(id string) error {
	sv, err := a.server(id)
	if err != nil {
		return err
	}
	_, err = a.mgr.Stop(sv)
	return err
}

// Restart para e inicia de novo. Se o servidor estiver desatualizado, o início passa
// pelo Start, que atualiza antes.
func (a *App) Restart(id string) error {
	sv, err := a.server(id)
	if err != nil {
		return err
	}
	if _, _, out := a.outdated(sv); !out {
		return a.mgr.Restart(id)
	}
	done, err := a.mgr.Stop(sv)
	if err != nil {
		return err
	}
	go func() {
		<-done
		time.Sleep(3 * time.Second)
		if err := a.Start(id); err != nil {
			a.mgr.Log(id).Add(L("Falha ao reiniciar: %v", "Restart failed: %v"), err)
		}
	}()
	return nil
}

func (a *App) Update(id string) error {
	sv, err := a.server(id)
	if err != nil {
		return err
	}
	return a.mgr.Update(sv, a.steamCMD, nil)
}

// --- configurações (formulário) ---

func loadInis(sv Server) (map[string]*IniFile, error) {
	files := map[string]*IniFile{}
	for _, f := range []string{"gus", "game"} {
		ini, err := readIniFile(sv.IniPath(f))
		if err != nil {
			return nil, err
		}
		files[f] = ini
	}
	return files, nil
}

func (a *App) GetSettings(id string) (map[string]string, error) {
	sv, err := a.server(id)
	if err != nil {
		return nil, err
	}
	files, err := loadInis(sv)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, s := range Schema {
		if v, ok := files[s.File].Get(s.Section, s.Key); ok {
			values[s.ID] = v
		}
	}
	// o que está pendente é o que vai valer no próximo início
	for k, v := range a.store.Pending(id) {
		if v == "" {
			delete(values, k)
		} else {
			values[k] = v
		}
	}
	return values, nil
}

// SaveSettings grava as opções do Config Editor. Com o servidor parado vai direto para
// os INIs; rodando, fica pendente e é aplicada quando ele parar (ver pending.go).
func (a *App) SaveSettings(id string, values map[string]string) (map[string]string, error) {
	sv, err := a.server(id)
	if err != nil {
		return nil, err
	}
	norm := map[string]string{}
	for _, s := range Schema {
		raw, present := values[s.ID]
		if !present {
			continue
		}
		v, err := normalizeValue(s, raw)
		if err != nil {
			return nil, err
		}
		norm[s.ID] = v
	}
	pending := a.store.Pending(id)
	for k, v := range norm {
		pending[k] = v
	}
	if a.mgr.Status(id).State != "stopped" {
		if err := a.store.SetPending(id, pending); err != nil {
			return nil, err
		}
		a.mgr.Log(id).Add(L("%d alteração(ões) do Config Editor guardada(s): serão aplicadas quando o servidor parar.",
			"%d Config Editor change(s) saved: they will be applied when the server stops."), len(norm))
		return a.GetSettings(id)
	}
	if err := writeSettings(sv, pending); err != nil {
		return nil, err
	}
	if err := a.store.SetPending(id, nil); err != nil {
		return nil, err
	}
	a.mgr.Log(id).Add("%s", L("Configurações gravadas nos INIs.", "Settings written to the INIs."))
	return a.GetSettings(id)
}

// PendingSettings lista as opções guardadas que ainda não foram gravadas nos INIs.
func (a *App) PendingSettings(id string) []string {
	out := []string{}
	for k := range a.store.Pending(id) {
		out = append(out, k)
	}
	return out
}

func normalizeValue(s Setting, v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	bad := fmt.Errorf(L("valor inválido para %s (%s): %q", "invalid value for %s (%s): %q"), s.local().Label, s.Key, v)
	switch s.Type {
	case "float":
		f, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64)
		if err != nil {
			return "", bad
		}
		out := strconv.FormatFloat(f, 'f', -1, 64)
		if !strings.Contains(out, ".") {
			out += ".0"
		}
		return out, nil
	case "int":
		n, err := strconv.Atoi(v)
		if err != nil {
			return "", bad
		}
		return strconv.Itoa(n), nil
	case "bool":
		switch strings.ToLower(v) {
		case "true":
			return "True", nil
		case "false":
			return "False", nil
		}
		return "", bad
	}
	if strings.ContainsAny(v, "\r\n") {
		return "", bad
	}
	return v, nil
}

// --- INI cru ---

func iniFile(f string) error {
	if f != "gus" && f != "game" {
		return errors.New(L("arquivo deve ser gus ou game", "file must be gus or game"))
	}
	return nil
}

func (a *App) GetIni(id, file string) (IniDoc, error) {
	sv, err := a.server(id)
	if err != nil {
		return IniDoc{}, err
	}
	if err := iniFile(file); err != nil {
		return IniDoc{}, err
	}
	text, err := readTextFile(sv.IniPath(file))
	return IniDoc{Content: text, Path: sv.IniPath(file)}, err
}

func (a *App) SaveIni(id, file, content string) (IniDoc, error) {
	sv, err := a.stopped(id)
	if err != nil {
		return IniDoc{}, err
	}
	if err := iniFile(file); err != nil {
		return IniDoc{}, err
	}
	content = strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\n", "\r\n")
	if err := writeTextFile(sv.IniPath(file), content); err != nil {
		return IniDoc{}, err
	}
	a.mgr.Log(id).Add(L("%s editado manualmente.", "%s edited manually."), sv.IniPath(file))
	return IniDoc{Content: content, Path: sv.IniPath(file)}, nil
}

// --- console ---

func (a *App) Log(id string, since int) []LogLine {
	return a.mgr.Log(id).Since(since)
}

func (a *App) Rcon(id, command string) (string, error) {
	sv, err := a.server(id)
	if err != nil {
		return "", err
	}
	command = strings.TrimSpace(command)
	if command == "" {
		return "", errors.New(L("comando vazio", "empty command"))
	}
	if a.mgr.Status(id).State != "running" {
		return "", errors.New(L("o servidor não está rodando", "the server is not running"))
	}
	out, err := rconCommand(sv.RCONPort, sv.AdminPassword, command, 10*time.Second)
	return strings.TrimSpace(out), err
}
