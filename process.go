package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Status struct {
	State     string     `json:"state"` // stopped | running | stopping | updating
	PID       int        `json:"pid,omitempty"`
	StartedAt *time.Time `json:"startedAt,omitempty"`
}

var stateLabel = map[string]string{
	"stopped":  "parado",
	"running":  "rodando",
	"stopping": "parando",
	"updating": "atualizando",
}

type instance struct {
	state   string
	proc    *os.Process
	started time.Time
	done    chan struct{}
	log     *LogBuffer
}

// Manager controla os processos dos servidores e das atualizações via SteamCMD.
type Manager struct {
	mu    sync.Mutex
	inst  map[string]*instance
	store *Store
}

func NewManager(store *Store) *Manager {
	return &Manager{inst: map[string]*instance{}, store: store}
}

func (m *Manager) getLocked(id string) *instance {
	in, ok := m.inst[id]
	if !ok {
		in = &instance{state: "stopped", log: NewLogBuffer(1000)}
		m.inst[id] = in
	}
	return in
}

func (m *Manager) Log(id string) *LogBuffer {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.getLocked(id).log
}

func (m *Manager) Status(id string) Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.getLocked(id)
	st := Status{State: in.state}
	if in.state == "running" || in.state == "stopping" {
		t := in.started
		st.StartedAt = &t
		if in.proc != nil {
			st.PID = in.proc.Pid
		}
	}
	return st
}

func (m *Manager) IsBusy(id string) bool {
	return m.Status(id).State != "stopped"
}

func (m *Manager) Forget(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.inst, id)
}

func (m *Manager) Start(sv Server) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.getLocked(sv.ID)
	if in.state != "stopped" {
		return fmt.Errorf(L("o servidor está %s", "the server is %s"), stateName(in.state))
	}
	exe := sv.ExePath()
	if _, err := os.Stat(exe); err != nil {
		return fmt.Errorf(L("executável não encontrado em %s — instale o servidor pelo botão Atualizar (SteamCMD)", "executable not found at %s — install the server with the Update button (SteamCMD)"), exe)
	}
	if err := applyPending(m.store, sv, in.log); err != nil {
		return fmt.Errorf(L("falha ao aplicar as alterações pendentes: %w", "failed to apply pending changes: %w"), err)
	}
	if err := sv.SyncIni(); err != nil {
		return fmt.Errorf(L("falha ao gravar o GameUserSettings.ini: %w", "failed to write GameUserSettings.ini: %w"), err)
	}
	cmd := exec.Command(exe, sv.LaunchArgs()...)
	cmd.Dir = filepath.Dir(exe)
	if sv.HideConsole {
		hideWindow(cmd)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf(L("falha ao iniciar: %w", "failed to start: %w"), err)
	}
	if sv.HideConsole {
		in.log.Add(L("Servidor iniciado (PID %d) sem janela de console.", "Server started (PID %d) without a console window."), cmd.Process.Pid)
	} else {
		in.log.Add(L("Servidor iniciado (PID %d).", "Server started (PID %d)."), cmd.Process.Pid)
	}
	in.log.Add("> %s", sv.CommandLine())
	m.watchLocked(sv.ID, in, cmd.Process, time.Now())
	if sv.HideConsole {
		go keepConsoleHidden(cmd.Process.Pid, in.done)
	}
	return nil
}

// Adopt passa a controlar um servidor que já estava rodando quando o painel abriu
// (por exemplo, iniciado antes de o painel ser fechado).
func (m *Manager) Adopt(sv Server, pid int, started time.Time) error {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	in := m.getLocked(sv.ID)
	if in.state != "stopped" {
		proc.Release()
		return fmt.Errorf(L("o servidor está %s", "the server is %s"), stateName(in.state))
	}
	in.log.Add(L("Servidor já estava rodando (PID %d): o painel voltou a controlá-lo.", "Server was already running (PID %d): the panel is controlling it again."), pid)
	m.watchLocked(sv.ID, in, proc, started)
	if sv.HideConsole {
		go keepConsoleHidden(pid, in.done)
	}
	return nil
}

// watchLocked marca o servidor como rodando e acompanha o processo até ele terminar.
func (m *Manager) watchLocked(id string, in *instance, proc *os.Process, started time.Time) {
	done := make(chan struct{})
	in.state, in.proc, in.started, in.done = "running", proc, started, done

	go func() {
		ps, err := proc.Wait()
		m.mu.Lock()
		unexpected := in.state == "running"
		in.state, in.proc = "stopped", nil
		// o ARK já reescreveu os INIs ao fechar: agora dá para gravar o que ficou pendente
		if cur, ok := m.store.Get(id); ok {
			if err := applyPending(m.store, cur, in.log); err != nil {
				in.log.Add(L("Falha ao aplicar as alterações pendentes: %v", "Failed to apply pending changes: %v"), err)
			}
		}
		close(done)
		m.mu.Unlock()

		code := "0"
		if err != nil {
			code = err.Error()
		} else if ps != nil {
			code = ps.String()
		}
		if !unexpected {
			in.log.Add("%s", L("Servidor parado.", "Server stopped."))
			return
		}
		in.log.Add(L("⚠ O servidor encerrou inesperadamente (%s).", "⚠ The server exited unexpectedly (%s)."), code)
		if cur, ok := m.store.Get(id); ok && cur.AutoRestart {
			in.log.Add("%s", L("Reinício automático em 10 segundos…", "Automatic restart in 10 seconds…"))
			time.Sleep(10 * time.Second)
			if cur, ok := m.store.Get(id); ok && cur.AutoRestart {
				if err := m.Start(cur); err != nil {
					in.log.Add(L("Falha no reinício automático: %v", "Automatic restart failed: %v"), err)
				}
			}
		}
	}()
}

// Stop tenta salvar o mundo e fechar pelo RCON; se não der, encerra o processo.
// Retorna um canal que fecha quando o processo terminar.
func (m *Manager) Stop(sv Server) (<-chan struct{}, error) {
	m.mu.Lock()
	in := m.getLocked(sv.ID)
	if in.state != "running" {
		m.mu.Unlock()
		return nil, fmt.Errorf(L("o servidor está %s", "the server is %s"), stateName(in.state))
	}
	in.state = "stopping"
	done, proc := in.done, in.proc
	m.mu.Unlock()

	go func() {
		wait := 5 * time.Second
		in.log.Add("%s", L("Salvando o mundo via RCON…", "Saving the world via RCON…"))
		if _, err := rconCommand(sv.RCONPort, sv.AdminPassword, "SaveWorld", 15*time.Second); err != nil {
			in.log.Add(L("Não foi possível salvar via RCON: %v", "Could not save via RCON: %v"), err)
		} else {
			in.log.Add("%s", L("Mundo salvo. Enviando DoExit…", "World saved. Sending DoExit…"))
			_, _ = rconCommand(sv.RCONPort, sv.AdminPassword, "DoExit", 10*time.Second)
			wait = 90 * time.Second
		}
		select {
		case <-done:
			return
		case <-time.After(wait):
		}
		in.log.Add("%s", L("Encerrando o processo à força.", "Killing the process."))
		_ = proc.Kill()
	}()
	return done, nil
}

func (m *Manager) Restart(id string) error {
	sv, ok := m.store.Get(id)
	if !ok {
		return errNotFound
	}
	done, err := m.Stop(sv)
	if err != nil {
		return err
	}
	go func() {
		<-done
		time.Sleep(3 * time.Second)
		if cur, ok := m.store.Get(id); ok {
			if err := m.Start(cur); err != nil {
				m.Log(id).Add(L("Falha ao reiniciar: %v", "Restart failed: %v"), err)
			}
		}
	}()
	return nil
}

// Update instala ou atualiza os arquivos do servidor pelo SteamCMD. O steamcmd.exe vem de
// resolve, que pode baixá-lo na primeira vez; por isso tudo roda em segundo plano e o
// andamento (e os erros) aparece no Console do servidor.
// steamcmdMu garante um SteamCMD rodando por vez (instalações e checagem de versão).
var steamcmdMu sync.Mutex

// then, se não for nil, roda depois de uma atualização sem erro (usado para iniciar em seguida).
func (m *Manager) Update(sv Server, resolve func(logf func(string, ...any)) (string, error), then func()) error {
	if err := os.MkdirAll(sv.InstallDir, 0o755); err != nil {
		return err
	}
	m.mu.Lock()
	in := m.getLocked(sv.ID)
	if in.state != "stopped" {
		m.mu.Unlock()
		return fmt.Errorf(L("o servidor está %s", "the server is %s"), stateName(in.state))
	}
	in.state = "updating"
	m.mu.Unlock()
	fail := func(format string, args ...any) {
		in.log.Add(format, args...)
		m.mu.Lock()
		in.state = "stopped"
		m.mu.Unlock()
	}

	go func() {
		steamcmd, err := resolve(in.log.Add)
		if err != nil {
			fail(L("⚠ Não foi possível preparar o SteamCMD: %v", "⚠ Could not set up SteamCMD: %v"), err)
			return
		}
		// Um SteamCMD por vez: duas cópias na mesma pasta do SteamCMD brigam pelo lock.
		if !steamcmdMu.TryLock() {
			in.log.Add("%s", L("Aguardando outra instalação terminar…", "Waiting for another install to finish…"))
			steamcmdMu.Lock()
		}
		defer steamcmdMu.Unlock()
		// Duas falhas têm conserto e cada uma ganha uma nova tentativa:
		//  - o SteamCMD se atualizou: reinicia e o processo original sai com código 7 sem
		//    ter atualizado o jogo;
		//  - instalação velha demais: a Steam nega a lista de arquivos da versão instalada
		//    e o SteamCMD termina com "state is 0x6". Tirando o appmanifest da frente, ele
		//    confere os arquivos que já estão na pasta e baixa só o que mudou.
		triedSelf, triedStale := false, false
		for {
			var res steamRun
			res, err = runSteamCMD(steamcmd, sv, in.log)
			switch {
			case err == nil:
			case res.selfUpdated && !triedSelf:
				triedSelf = true
				in.log.Add("%s", L("↻ O SteamCMD se atualizou; rodando de novo para atualizar o servidor…",
					"↻ SteamCMD updated itself; running again to update the server…"))
				continue
			case res.staleManifest && !triedStale:
				triedStale = true
				if aerr := setAsideManifest(sv); aerr != nil {
					in.log.Add(L("⚠ Não consegui renomear o appmanifest: %v", "⚠ Could not rename the appmanifest: %v"), aerr)
					break
				}
				in.log.Add("%s", L("↻ A Steam não aceita mais atualizar a partir da versão instalada. Conferindo os arquivos da pasta e baixando só o que mudou…",
					"↻ Steam no longer updates from the installed build. Checking the files in the folder and downloading only what changed…"))
				continue
			}
			break
		}
		m.mu.Lock()
		in.state = "stopped"
		m.mu.Unlock()
		if err != nil {
			in.log.Add(L("⚠ SteamCMD terminou com erro: %v", "⚠ SteamCMD finished with an error: %v"), err)
			return
		}
		in.log.Add("%s", L("✔ SteamCMD concluído.", "✔ SteamCMD finished."))
		if then != nil {
			then()
		}
	}()
	return nil
}

// runSteamCMD roda uma vez o app_update e manda a saída para o log. selfUpdated diz se o
// SteamCMD terminou se reiniciando por causa de uma atualização dele mesmo.
// steamRun diz por que uma execução do SteamCMD falhou, quando dá para tentar de novo.
type steamRun struct {
	selfUpdated   bool // saiu com código 7 depois de se atualizar
	staleManifest bool // "state is 0x6": a versão instalada é velha demais para a Steam
}

func runSteamCMD(steamcmd string, sv Server, log *LogBuffer) (res steamRun, err error) {
	cmd := exec.Command(steamcmd, "+force_install_dir", sv.InstallDir, "+login", "anonymous",
		"+app_update", sv.SteamAppID(), "validate", "+quit")
	cmd.Dir = filepath.Dir(steamcmd)
	hideWindow(cmd)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return res, err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return res, fmt.Errorf(L("falha ao executar o steamcmd: %w", "failed to run steamcmd: %w"), err)
	}
	log.Add(L("SteamCMD: instalando/atualizando app %s em %s", "SteamCMD: installing/updating app %s in %s"), sv.SteamAppID(), sv.InstallDir)
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	sc.Split(splitLines)
	sawRelaunch, sawStale := false, false
	for sc.Scan() {
		if t := strings.TrimSpace(sc.Text()); t != "" {
			log.Add("%s", t)
			sawRelaunch = sawRelaunch || isSteamCMDRelaunch(t)
			sawStale = sawStale || isStaleManifestError(t)
		}
	}
	err = cmd.Wait()
	if err != nil {
		var exitErr *exec.ExitError
		res.selfUpdated = sawRelaunch && errors.As(err, &exitErr) && exitErr.ExitCode() == 7
		res.staleManifest = sawStale
	}
	return res, err
}

// isStaleManifestError reconhece "Error! App 'X' state is 0x6 after update job.", que o
// SteamCMD escreve quando não consegue a lista de arquivos da versão instalada.
func isStaleManifestError(line string) bool {
	l := strings.ToLower(line)
	return strings.Contains(l, "state is 0x6 after update job")
}

// setAsideManifest renomeia o appmanifest da pasta do servidor para .antigo. Sem ele, o
// SteamCMD trata a pasta como instalação nova e reaproveita os arquivos que já existem.
func setAsideManifest(sv Server) error {
	p := filepath.Join(sv.InstallDir, "steamapps", "appmanifest_"+sv.SteamAppID()+".acf")
	if _, err := os.Stat(p); err != nil {
		return err
	}
	_ = os.Remove(p + ".antigo")
	return os.Rename(p, p+".antigo")
}

// isSteamCMDRelaunch reconhece a linha que o SteamCMD escreve antes de se reiniciar.
func isSteamCMDRelaunch(line string) bool {
	return strings.Contains(strings.ToLower(line), "update complete, launching")
}

// splitLines separa por \n ou \r (o SteamCMD usa \r no progresso).
func splitLines(data []byte, atEOF bool) (int, []byte, error) {
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// --- log em memória ---

type LogLine struct {
	Seq  int       `json:"seq"`
	Time time.Time `json:"time"`
	Text string    `json:"text"`
}

type LogBuffer struct {
	mu    sync.Mutex
	lines []LogLine
	next  int
	max   int
}

func NewLogBuffer(max int) *LogBuffer { return &LogBuffer{max: max, next: 1} }

func (l *LogBuffer) Add(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, LogLine{Seq: l.next, Time: time.Now(), Text: fmt.Sprintf(format, args...)})
	l.next++
	if len(l.lines) > l.max {
		l.lines = l.lines[len(l.lines)-l.max:]
	}
}

func (l *LogBuffer) Since(seq int) []LogLine {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []LogLine{}
	for _, ln := range l.lines {
		if ln.Seq > seq {
			out = append(out, ln)
		}
	}
	return out
}
