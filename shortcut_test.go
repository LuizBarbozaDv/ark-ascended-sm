package main

import (
	goruntime "runtime"
	"testing"
)

func TestWantsShortcut(t *testing.T) {
	if goruntime.GOOS != "windows" {
		if wantsShortcut(`C:\Apps\ark-ascended-sm.exe`, false, "") {
			t.Fatal("fora do Windows não deve criar atalho")
		}
		return
	}
	cases := []struct {
		exe      string
		packaged bool
		data     string
		want     bool
	}{
		{`C:\Users\x\Downloads\ark-ascended-sm.exe`, false, "", true},
		{`C:\Apps\Painel ARK.exe`, false, "", true},
		{`C:\proj\build\bin\ark-ascended-sm-dev.exe`, false, "", false},
		{`C:\proj\build\bin\ark-ascended-sm-selftest.exe`, false, "", false},
		{`C:\Users\x\Downloads\ark-ascended-sm.exe`, true, "", false},
		{`C:\Users\x\Downloads\ark-ascended-sm.exe`, false, `C:\tmp\dados`, false},
		{``, false, "", false},
	}
	for _, c := range cases {
		if got := wantsShortcut(c.exe, c.packaged, c.data); got != c.want {
			t.Errorf("wantsShortcut(%q, %v, %q) = %v, quero %v", c.exe, c.packaged, c.data, got, c.want)
		}
	}
}
