package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// steamcmdZipURL é o endereço oficial da Valve para o SteamCMD de Windows.
const steamcmdZipURL = "https://steamcdn-a.akamaihd.net/client/installer/steamcmd.zip"

// managedSteamCMD é onde o painel guarda o SteamCMD que ele mesmo baixa.
func managedSteamCMD(dataDir string) string {
	return filepath.Join(dataDir, "steamcmd", "steamcmd.exe")
}

// steamCMD devolve o steamcmd.exe a usar. Vale o caminho configurado (de versões antigas
// do painel) se ele existir; senão, o da pasta de dados, baixado na primeira vez.
func (a *App) steamCMD(logf func(string, ...any)) (string, error) {
	if p := a.store.Config().SteamCMDPath; p != "" {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	exe := managedSteamCMD(a.store.dir)
	if _, err := os.Stat(exe); err == nil {
		return exe, nil
	}
	logf("%s", L("Baixando o SteamCMD da Valve (só na primeira vez)…", "Downloading SteamCMD from Valve (first time only)…"))
	if err := downloadSteamCMD(steamcmdZipURL, exe); err != nil {
		return "", err
	}
	logf("%s", L("✔ SteamCMD baixado. Na primeira execução ele se atualiza sozinho, o que leva alguns minutos.",
		"✔ SteamCMD downloaded. On its first run it updates itself, which takes a few minutes."))
	return exe, nil
}

// downloadSteamCMD baixa o zip e extrai só o steamcmd.exe para dest.
func downloadSteamCMD(url, dest string) error {
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf(L("baixando o SteamCMD: %w", "downloading SteamCMD: %w"), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf(L("baixando o SteamCMD: resposta %s", "downloading SteamCMD: response %s"), resp.Status)
	}
	const maxZip = 64 << 20
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxZip+1))
	if err != nil {
		return fmt.Errorf(L("baixando o SteamCMD: %w", "downloading SteamCMD: %w"), err)
	}
	if len(data) > maxZip {
		return errors.New(L("o arquivo do SteamCMD veio grande demais", "the SteamCMD file is too large"))
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf(L("o arquivo do SteamCMD não é um zip válido: %w", "the SteamCMD file is not a valid zip: %w"), err)
	}
	for _, f := range zr.File {
		if !strings.EqualFold(filepath.Base(f.Name), "steamcmd.exe") || f.FileInfo().IsDir() {
			continue
		}
		return extractTo(f, dest)
	}
	return errors.New(L("o zip do SteamCMD não tem o steamcmd.exe", "the SteamCMD zip has no steamcmd.exe"))
}

func extractTo(f *zip.File, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	tmp := dest + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, io.LimitReader(rc, 64<<20)); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}
