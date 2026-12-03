package main

import (
	"encoding/json"
	"log"
)

// Alterações pendentes do Config Editor.
//
// Com o servidor rodando não dá para gravar os INIs: ao fechar, o ARK reescreve o
// GameUserSettings.ini com o que tem na memória e desfaria a mudança. Então o painel
// guarda as alterações no banco (id da opção -> valor já normalizado; "" = voltar ao
// padrão) e grava nos INIs quando o processo termina e, por garantia, antes do
// próximo início.

func pendingKey(id string) string { return "pending:" + id }

func (s *Store) Pending(id string) map[string]string {
	out := map[string]string{}
	if raw := s.getConfig(pendingKey(id)); raw != "" {
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			log.Printf("banco: alterações pendentes de %s inválidas: %v", id, err)
		}
	}
	return out
}

func (s *Store) SetPending(id string, values map[string]string) error {
	if len(values) == 0 {
		_, err := s.db.Exec(`DELETE FROM config WHERE key = ?`, pendingKey(id))
		return err
	}
	b, err := json.Marshal(values)
	if err != nil {
		return err
	}
	return s.setConfig(pendingKey(id), string(b))
}

// writeSettings grava nos INIs valores já normalizados (id da opção -> valor).
func writeSettings(sv Server, values map[string]string) error {
	files, err := loadInis(sv)
	if err != nil {
		return err
	}
	changed := map[string]bool{}
	for _, s := range Schema {
		v, present := values[s.ID]
		if !present {
			continue
		}
		if v == "" {
			files[s.File].Delete(s.Section, s.Key)
		} else {
			files[s.File].Set(s.Section, s.Key, v)
		}
		changed[s.File] = true
		if s.Key == clampKey {
			applyOfficialClamps(files[game], v == "True")
			changed[game] = true
		}
	}
	for f := range changed {
		if err := writeTextFile(sv.IniPath(f), files[f].String()); err != nil {
			return err
		}
	}
	return nil
}

// applyPending grava as alterações pendentes do servidor (se houver) e as apaga do banco.
// Só deve ser chamada com o servidor parado.
func applyPending(store *Store, sv Server, lb *LogBuffer) error {
	values := store.Pending(sv.ID)
	if len(values) == 0 {
		return nil
	}
	if err := writeSettings(sv, values); err != nil {
		return err
	}
	if lb != nil {
		lb.Add(L("%d alteração(ões) do Config Editor aplicada(s) nos INIs.", "%d Config Editor change(s) applied to the INIs."), len(values))
	}
	return store.SetPending(sv.ID, nil)
}
