package main

import "testing"

func TestIniPreservesUnknownAndDuplicates(t *testing.T) {
	src := "[ServerSettings]\r\nXPMultiplier=1.0\r\n; comentário\r\nFoo=bar\r\n\r\n" +
		"[/script/shootergame.shootergamemode]\r\nOverrideEngramEntries=(EngramIndex=0)\r\nOverrideEngramEntries=(EngramIndex=1)\r\n"
	f := ParseIni(src)

	if v, ok := f.Get("serversettings", "xpmultiplier"); !ok || v != "1.0" {
		t.Fatalf("Get = %q, %v", v, ok)
	}
	f.Set("ServerSettings", "XPMultiplier", "3.0")
	f.Set("ServerSettings", "TamingSpeedMultiplier", "5.0")
	f.Set("/Script/ShooterGame.ShooterGameMode", "BabyMatureSpeedMultiplier", "10.0")
	f.Set("MessageOfTheDay", "Message", "Bem-vindo")

	want := "[ServerSettings]\r\nXPMultiplier=3.0\r\n; comentário\r\nFoo=bar\r\nTamingSpeedMultiplier=5.0\r\n\r\n" +
		"[/script/shootergame.shootergamemode]\r\nOverrideEngramEntries=(EngramIndex=0)\r\nOverrideEngramEntries=(EngramIndex=1)\r\nBabyMatureSpeedMultiplier=10.0\r\n\r\n" +
		"[MessageOfTheDay]\r\nMessage=Bem-vindo\r\n"
	if got := f.String(); got != want {
		t.Fatalf("saída inesperada:\n%q\nesperado:\n%q", got, want)
	}

	f.Delete("ServerSettings", "XPMultiplier")
	if _, ok := f.Get("ServerSettings", "XPMultiplier"); ok {
		t.Fatal("Delete não removeu a chave")
	}
}

func TestIniFromEmpty(t *testing.T) {
	f := ParseIni("")
	f.Set("ServerSettings", "RCONEnabled", "True")
	if got := f.String(); got != "[ServerSettings]\r\nRCONEnabled=True\r\n" {
		t.Fatalf("got %q", got)
	}
}

func TestDecodeUTF16(t *testing.T) {
	b := []byte{0xFF, 0xFE, 'A', 0, '=', 0, '1', 0}
	if got := decodeText(b); got != "A=1" {
		t.Fatalf("got %q", got)
	}
}
