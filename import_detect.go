package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Ao importar uma instalação, o mapa (e às vezes portas, mods e cluster) não fica no
// GameUserSettings.ini: vem da linha de comando. Por isso o painel procura, nesta ordem:
//  1. um script de início (.bat/.cmd) na pasta do servidor que chame o ArkAscendedServer.exe;
//  2. os saves em ShooterGame\Saved\SavedArks\<Mapa>\<Mapa>.ark (o mais recente vence).

var (
	reLaunchMap = regexp.MustCompile(`(?i)ArkAscendedServer(?:\.exe)?"?\s+"?([A-Za-z0-9_\-]+)\?`)
	reQueryOpt  = regexp.MustCompile(`\?([A-Za-z]+)=("[^"]*"|[^?\s"]*)`)
	reDashOpt   = regexp.MustCompile(`(?i)(?:^|\s)-([A-Za-z]+)(?:=("[^"]*"|\S*))?`)
)

// launchInfo é o que deu para tirar do script de início.
type launchInfo struct {
	Script      string
	Map         string
	SessionName string
	Port        int
	RCONPort    int
	MaxPlayers  int
	Mods        string
	ClusterID   string
	NoBattlEye  bool
	Crossplay   bool
	Extra       []string
}

// argumentos que o painel já monta sozinho (ou que não devem ser copiados, como chaves de API)
var dashHandled = map[string]bool{
	"log": true, "port": true, "queryport": true, "rconport": true, "mods": true, "winlivemaxplayers": true,
	"nobattleye": true, "clusterid": true, "clusterdiroverride": true, "curseforgeapikey": true,
	"serverplatform": true, "crossplay": true,
}

// findLaunchScript procura o .bat/.cmd mais recente da pasta que inicia este servidor.
func findLaunchScript(dir string) (string, string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", ""
	}
	var best, bestLine string
	var bestTime time.Time
	for _, e := range entries {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if e.IsDir() || (ext != ".bat" && ext != ".cmd") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil || len(data) > 256*1024 {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "::") || strings.HasPrefix(strings.ToLower(line), "rem ") {
				continue
			}
			if reLaunchMap.MatchString(line) {
				info, _ := e.Info()
				if best == "" || (info != nil && info.ModTime().After(bestTime)) {
					best, bestLine = path, line
					if info != nil {
						bestTime = info.ModTime()
					}
				}
				break
			}
		}
	}
	return best, bestLine
}

func parseLaunchLine(line string) launchInfo {
	var li launchInfo
	m := reLaunchMap.FindStringSubmatchIndex(line)
	if m == nil {
		return li
	}
	li.Map = line[m[2]:m[3]]
	rest := line[m[3]:]
	// opções ?Chave=Valor vão até o primeiro espaço fora de aspas
	query, dashes := splitQuery(rest)
	atoi := func(s string) int { n, _ := strconv.Atoi(strings.Trim(s, `"`)); return n }
	for _, q := range reQueryOpt.FindAllStringSubmatch(query, -1) {
		switch strings.ToLower(q[1]) {
		case "sessionname":
			li.SessionName = strings.Trim(q[2], `"`)
		case "port":
			li.Port = atoi(q[2])
		case "rconport":
			li.RCONPort = atoi(q[2])
		case "maxplayers":
			li.MaxPlayers = atoi(q[2])
		}
	}
	for _, d := range reDashOpt.FindAllStringSubmatch(dashes, -1) {
		name, val := strings.ToLower(d[1]), strings.Trim(d[2], `"`)
		switch name {
		case "port":
			if li.Port == 0 {
				li.Port = atoi(val)
			}
		case "rconport":
			if li.RCONPort == 0 {
				li.RCONPort = atoi(val)
			}
		case "winlivemaxplayers":
			li.MaxPlayers = atoi(val)
		case "mods":
			li.Mods = val
		case "clusterid":
			li.ClusterID = val
		case "nobattleye":
			li.NoBattlEye = true
		case "serverplatform":
			li.Crossplay = li.Crossplay || crossplayPlatform(val)
		case "crossplay":
			li.Crossplay = true
		}
		if !dashHandled[name] {
			li.Extra = append(li.Extra, strings.TrimSpace(d[0]))
		}
	}
	return li
}

// splitQuery separa "?listen?Port=1?SessionName="a b" -log -mods=1" em parte ? e parte -.
func splitQuery(s string) (string, string) {
	inQuote := false
	for i, r := range s {
		switch {
		case r == '"':
			inQuote = !inQuote
		case (r == ' ' || r == '\t') && !inQuote:
			return s[:i], s[i:]
		}
	}
	return s, ""
}

// mapFromSaves devolve o mapa do save mais recente em SavedArks.
func mapFromSaves(installDir string) string {
	root := filepath.Join(installDir, "ShooterGame", "Saved", "SavedArks")
	entries, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	best, bestTime := "", time.Time{}
	for _, e := range entries {
		if !e.IsDir() || !reMap.MatchString(e.Name()) {
			continue
		}
		st, err := os.Stat(filepath.Join(root, e.Name(), e.Name()+".ark"))
		if err != nil {
			continue
		}
		if best == "" || st.ModTime().After(bestTime) {
			best, bestTime = e.Name(), st.ModTime()
		}
	}
	return best
}
