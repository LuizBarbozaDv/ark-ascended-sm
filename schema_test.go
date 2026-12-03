package main

import "testing"

func TestSchemaConsistente(t *testing.T) {
	tabs := map[string]int{}
	for _, tb := range ConfigTabs {
		tabs[tb.ID] = 0
	}
	ids := map[string]bool{}
	for _, s := range Schema {
		if ids[s.ID] {
			t.Errorf("opção repetida: %s", s.ID)
		}
		ids[s.ID] = true
		if _, ok := tabs[s.Tab]; !ok {
			t.Errorf("%s está na aba inexistente %q", s.Key, s.Tab)
		}
		tabs[s.Tab]++
		if s.Label == "" || s.Group == "" {
			t.Errorf("%s sem rótulo ou grupo", s.Key)
		}
		if s.Type == "bool" && s.Default != "True" && s.Default != "False" {
			t.Errorf("%s: padrão booleano inválido %q", s.Key, s.Default)
		}
		if s.Rate && s.Type != "float" {
			t.Errorf("%s: só multiplicadores entram na taxa rápida", s.Key)
		}
		if (s.Type == "float") && s.Max <= s.Min {
			t.Errorf("%s: faixa do slider inválida", s.Key)
		}
	}
	for id, n := range tabs {
		if n == 0 {
			t.Errorf("aba %q sem opções", id)
		}
	}
}
