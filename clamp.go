package main

import "strings"

// ClampItemStats liga o limite de atributos dos itens. Sozinho ele não limita nada:
// os tetos vêm das linhas ItemStatClamps[N] do Game.ini. Os valores abaixo são os
// usados nos servidores oficiais (ark.wiki.gg, "Server configuration"):
// 1 = armadura (armaduras e selas), 3 = dano de armas.
const clampKey = "ClampItemStats"

var officialClamps = [][2]string{
	{"ItemStatClamps[1]", "19800"},
	{"ItemStatClamps[3]", "19800"},
}

func applyOfficialClamps(gameIni *IniFile, on bool) {
	for _, c := range officialClamps {
		if on {
			gameIni.Set(secMode, c[0], c[1])
		} else {
			gameIni.Delete(secMode, c[0])
		}
	}
}

// clampArg acrescenta ?ClampItemStats=True à linha de comando quando a opção está
// ligada no GameUserSettings.ini (o ARK lê essa opção da linha de comando).
func (sv *Server) clampArg() string {
	ini, err := readIniFile(sv.IniPath("gus"))
	if err != nil {
		return ""
	}
	if v, ok := ini.Get(secServer, clampKey); ok && strings.EqualFold(strings.TrimSpace(v), "true") {
		return "?ClampItemStats=True"
	}
	return ""
}
