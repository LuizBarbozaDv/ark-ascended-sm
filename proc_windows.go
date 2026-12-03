//go:build windows

package main

import (
	"os/exec"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32                      = syscall.NewLazyDLL("kernel32.dll")
	user32                        = syscall.NewLazyDLL("user32.dll")
	procEnumWindows               = user32.NewProc("EnumWindows")
	procGetWindowThreadProcessID  = user32.NewProc("GetWindowThreadProcessId")
	procGetClassName              = user32.NewProc("GetClassNameW")
	procIsWindowVisible           = user32.NewProc("IsWindowVisible")
	procShowWindow                = user32.NewProc("ShowWindow")
	procQueryFullProcessImageName = kernel32.NewProc("QueryFullProcessImageNameW")
	procGetCurrentPackageFullName = kernel32.NewProc("GetCurrentPackageFullName")
)

// runningPackaged diz se o painel foi aberto de dentro de um app empacotado (MSIX),
// caso em que o Windows isola o AppData dele numa pasta privada desse app.
func runningPackaged() bool {
	if procGetCurrentPackageFullName.Find() != nil {
		return false
	}
	var n uint32
	r, _, _ := procGetCurrentPackageFullName.Call(uintptr(unsafe.Pointer(&n)), 0)
	return r != 15700 // APPMODEL_ERROR_NO_PACKAGE
}

const processQueryLimitedInformation = 0x1000

type runningProc struct {
	PID     int
	Exe     string
	Started time.Time
}

// listProcesses devolve os processos com esse nome de executável, com o caminho completo.
func listProcesses(name string) []runningProc {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer syscall.CloseHandle(snap)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var out []runningProc
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		if !strings.EqualFold(syscall.UTF16ToString(e.ExeFile[:]), name) {
			continue
		}
		h, oerr := syscall.OpenProcess(processQueryLimitedInformation, false, e.ProcessID)
		if oerr != nil {
			continue
		}
		buf := make([]uint16, 1024)
		n := uint32(len(buf))
		ok, _, _ := procQueryFullProcessImageName.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
		started := time.Now()
		var c, x, k, u syscall.Filetime
		if syscall.GetProcessTimes(h, &c, &x, &k, &u) == nil {
			started = time.Unix(0, c.Nanoseconds())
		}
		syscall.CloseHandle(h)
		if ok != 0 {
			out = append(out, runningProc{PID: int(e.ProcessID), Exe: syscall.UTF16ToString(buf[:n]), Started: started})
		}
	}
	return out
}

// hideWindow inicia o processo sem mostrar janela.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

// O ASA não usa o console do Windows: ele cria a própria janela "Server Console"
// (classe FConsoleWindow), mesmo sem -log, e ignora o pedido de iniciar escondido.
// hideConsoleWindows esconde essas janelas do processo e diz quantas escondeu.
func hideConsoleWindows(pid int) int {
	hidden := 0
	cb := syscall.NewCallback(func(h, _ uintptr) uintptr {
		var owner uint32
		procGetWindowThreadProcessID.Call(h, uintptr(unsafe.Pointer(&owner)))
		if int(owner) != pid {
			return 1
		}
		if v, _, _ := procIsWindowVisible.Call(h); v == 0 {
			return 1
		}
		buf := make([]uint16, 64)
		n, _, _ := procGetClassName.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if syscall.UTF16ToString(buf[:n]) == "FConsoleWindow" {
			procShowWindow.Call(h, 0) // SW_HIDE
			hidden++
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return hidden
}

// keepConsoleHidden esconde a janela de console do servidor enquanto ele roda: ela
// aparece alguns segundos depois do início, então confere a cada segundo nos primeiros
// 2 minutos e depois a cada 15 s (caso o ARK a mostre de novo).
func keepConsoleHidden(pid int, done <-chan struct{}) {
	start := time.Now()
	for {
		hideConsoleWindows(pid)
		wait := time.Second
		if time.Since(start) > 2*time.Minute {
			wait = 15 * time.Second
		}
		select {
		case <-done:
			return
		case <-time.After(wait):
		}
	}
}
