package main

import (
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
)

// shortcutDoneKey marca, na tabela config, que o atalho da área de trabalho já foi
// oferecido. Ele é criado uma vez só: se o usuário apagar, o painel não recria.
const shortcutDoneKey = "desktopShortcut"

// shortcutScript cria "<Área de Trabalho>\Ark Ascended SM.lnk" apontando para o exe.
// A pasta vem de GetFolderPath('Desktop'), que respeita a área de trabalho no OneDrive.
// Os caminhos chegam por variáveis de ambiente, para não depender de aspas.
const shortcutScript = `$d = [Environment]::GetFolderPath('Desktop')
if (-not $d) { exit 1 }
$p = Join-Path $d 'Ark Ascended SM.lnk'
if (Test-Path -LiteralPath $p) { exit 0 }
$s = (New-Object -ComObject WScript.Shell).CreateShortcut($p)
$s.TargetPath = $env:ARKSM_EXE
$s.WorkingDirectory = Split-Path -Parent $env:ARKSM_EXE
$s.IconLocation = $env:ARKSM_EXE + ',0'
$s.Description = 'Ark Ascended SM'
$s.Save()`

// wantsShortcut diz se este executável deve criar o atalho: só o exe de release,
// nunca o de desenvolvimento, o do autoteste ou um painel com pasta de dados de teste.
func wantsShortcut(exe string, packaged bool, dataOverride string) bool {
	if goruntime.GOOS != "windows" || packaged || dataOverride != "" || exe == "" {
		return false
	}
	name := strings.ToLower(filepath.Base(exe))
	return strings.HasSuffix(name, ".exe") && !strings.Contains(name, "-dev") && !strings.Contains(name, "selftest")
}

// ensureDesktopShortcut cria o atalho na primeira abertura do painel.
func (a *App) ensureDesktopShortcut() {
	if a.store.getConfig(shortcutDoneKey) != "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	if !wantsShortcut(exe, runningPackaged(), os.Getenv("ARKSM_DATA")) {
		return
	}
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", shortcutScript)
	cmd.Env = append(os.Environ(), "ARKSM_EXE="+exe)
	hideWindow(cmd)
	if err := cmd.Run(); err != nil {
		return // tenta de novo na próxima abertura
	}
	_ = a.store.setConfig(shortcutDoneKey, "1")
}
