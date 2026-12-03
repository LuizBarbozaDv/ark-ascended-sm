package main

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// IniFile é um parser de INI que preserva tudo o que não entende:
// comentários, linhas em branco, chaves repetidas (muito comuns no Game.ini
// do ARK, ex: OverrideEngramEntries) e a ordem original das linhas.
// Só as chaves que o painel altera são tocadas.
type IniFile struct {
	sections []*iniSection
}

type iniSection struct {
	name   string // vazio = linhas antes do primeiro [cabeçalho]
	header string
	lines  []iniLine
}

type iniLine struct {
	raw   string
	key   string
	value string
	isKV  bool
}

func ParseIni(text string) *IniFile {
	f := &IniFile{sections: []*iniSection{{}}}
	if text == "" {
		return f
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimSuffix(text, "\n")
	cur := f.sections[0]
	for _, ln := range strings.Split(text, "\n") {
		t := strings.TrimSpace(ln)
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") && len(t) > 2 {
			cur = &iniSection{name: t[1 : len(t)-1], header: t}
			f.sections = append(f.sections, cur)
			continue
		}
		if t != "" && !strings.HasPrefix(t, ";") && !strings.HasPrefix(t, "#") {
			if i := strings.Index(t, "="); i > 0 {
				cur.lines = append(cur.lines, iniLine{key: strings.TrimSpace(t[:i]), value: t[i+1:], isKV: true})
				continue
			}
		}
		cur.lines = append(cur.lines, iniLine{raw: ln})
	}
	return f
}

func (f *IniFile) String() string {
	var out []string
	for _, s := range f.sections {
		if s.header != "" {
			out = append(out, s.header)
		}
		for _, l := range s.lines {
			if l.isKV {
				out = append(out, l.key+"="+l.value)
			} else {
				out = append(out, l.raw)
			}
		}
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\r\n") + "\r\n"
}

func (f *IniFile) section(name string, create bool) *iniSection {
	for _, s := range f.sections {
		if s.header != "" && strings.EqualFold(s.name, name) {
			return s
		}
	}
	if !create {
		return nil
	}
	// linha em branco separando da seção anterior, se o arquivo já tiver conteúdo
	last := f.sections[len(f.sections)-1]
	if (last.header != "" || len(last.lines) > 0) && !last.endsBlank() {
		last.lines = append(last.lines, iniLine{raw: ""})
	}
	s := &iniSection{name: name, header: "[" + name + "]"}
	f.sections = append(f.sections, s)
	return s
}

func (s *iniSection) endsBlank() bool {
	if len(s.lines) == 0 {
		return false
	}
	l := s.lines[len(s.lines)-1]
	return !l.isKV && strings.TrimSpace(l.raw) == ""
}

func (f *IniFile) Get(section, key string) (string, bool) {
	s := f.section(section, false)
	if s == nil {
		return "", false
	}
	for _, l := range s.lines {
		if l.isKV && strings.EqualFold(l.key, key) {
			return strings.TrimSpace(l.value), true
		}
	}
	return "", false
}

// Set altera a primeira ocorrência da chave ou adiciona no fim da seção.
func (f *IniFile) Set(section, key, value string) {
	s := f.section(section, true)
	for i, l := range s.lines {
		if l.isKV && strings.EqualFold(l.key, key) {
			s.lines[i].value = value
			return
		}
	}
	pos := len(s.lines)
	for pos > 0 && !s.lines[pos-1].isKV && strings.TrimSpace(s.lines[pos-1].raw) == "" {
		pos--
	}
	s.lines = append(s.lines, iniLine{})
	copy(s.lines[pos+1:], s.lines[pos:])
	s.lines[pos] = iniLine{key: key, value: value, isKV: true}
}

// Delete remove todas as ocorrências da chave (o jogo volta ao valor padrão).
func (f *IniFile) Delete(section, key string) {
	s := f.section(section, false)
	if s == nil {
		return
	}
	kept := s.lines[:0]
	for _, l := range s.lines {
		if l.isKV && strings.EqualFold(l.key, key) {
			continue
		}
		kept = append(kept, l)
	}
	s.lines = kept
}

// --- arquivos ---

func readTextFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return decodeText(b), nil
}

func readIniFile(path string) (*IniFile, error) {
	t, err := readTextFile(path)
	if err != nil {
		return nil, err
	}
	return ParseIni(t), nil
}

// decodeText trata UTF-8 com BOM e UTF-16 (alguns editores salvam os INIs assim).
func decodeText(b []byte) string {
	switch {
	case len(b) >= 3 && b[0] == 0xEF && b[1] == 0xBB && b[2] == 0xBF:
		return string(b[3:])
	case len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE:
		return decodeUTF16(b[2:], binary.LittleEndian)
	case len(b) >= 2 && b[0] == 0xFE && b[1] == 0xFF:
		return decodeUTF16(b[2:], binary.BigEndian)
	}
	return string(b)
}

func decodeUTF16(b []byte, order binary.ByteOrder) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = order.Uint16(b[i*2:])
	}
	return string(utf16.Decode(u))
}

// writeTextFile grava de forma atômica e guarda a versão anterior em .bak.
func writeTextFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		if err := copyFile(path, path+".bak"); err != nil {
			return err
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
