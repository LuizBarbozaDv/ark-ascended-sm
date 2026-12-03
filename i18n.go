package main

import (
	"sync/atomic"
)

// Idioma do painel: "pt-BR" (padrão) ou "en". Fica na tabela config do banco.
var curLang atomic.Value

func setLang(l string) {
	if l != "en" {
		l = "pt-BR"
	}
	curLang.Store(l)
}

func isEN() bool {
	v, _ := curLang.Load().(string)
	return v == "en"
}

// L devolve o texto no idioma atual do painel.
func L(pt, en string) string {
	if isEN() {
		return en
	}
	return pt
}

func stateName(state string) string {
	if isEN() {
		return map[string]string{"stopped": "stopped", "running": "running", "stopping": "stopping", "updating": "updating"}[state]
	}
	return stateLabel[state]
}

type notFoundError struct{}

func (notFoundError) Error() string { return L("servidor não encontrado", "server not found") }
