package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fakeCF(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "chave-boa" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/v1/mods/search":
			q := r.URL.Query()
			if q.Get("gameId") != "83374" || q.Get("searchFilter") != "dino" || q.Get("sortField") != "6" || q.Get("classId") != "5" || q.Get("index") != "30" {
				t.Errorf("parâmetros errados: %s", r.URL.RawQuery)
			}
			w.Write([]byte(`{"data":[{"id":928708,"name":"Dino Storage","summary":"Guarda dinos","links":{"websiteUrl":"https://x/dino"},
				"logo":{"thumbnailUrl":"https://img/t.png","url":"https://img/f.png"},"authors":[{"name":"Fulano"}],
				"downloadCount":1234567.0,"dateModified":"2026-11-30T10:00:00Z","categories":[{"name":"QoL"}],"classId":5,"isAvailable":true}],
				"pagination":{"index":30,"pageSize":30,"resultCount":1,"totalCount":31}}`))
		case "/v1/mods":
			var body struct {
				ModIDs []int `json:"modIds"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if r.Method != "POST" || len(body.ModIDs) != 2 {
				t.Errorf("corpo errado: %v %+v", r.Method, body)
			}
			w.Write([]byte(`{"data":[{"id":2,"name":"B"},{"id":1,"name":"A"}]}`))
		case "/v1/games/83374":
			w.Write([]byte(`{"data":{"id":83374,"name":"ARK: Survival Ascended"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	old := cfBaseURL
	cfBaseURL = srv.URL
	t.Cleanup(func() { cfBaseURL = old })
	return srv
}

func TestCurseForge(t *testing.T) {
	fakeCF(t)
	if _, err := newCFClient("  "); err == nil {
		t.Fatal("chave vazia deveria dar erro")
	}
	bad, _ := newCFClient("errada")
	if _, err := bad.Game(); err == nil || !strings.Contains(err.Error(), "chave") {
		t.Fatalf("esperava erro de chave: %v", err)
	}
	c, _ := newCFClient("chave-boa")
	if name, err := c.Game(); err != nil || name != "ARK: Survival Ascended" {
		t.Fatalf("game = %q, %v", name, err)
	}
	page, err := c.Search("dino", cfSortDownloads, 5, 30)
	if err != nil || len(page.Mods) != 1 || page.Total != 31 {
		t.Fatalf("busca: %+v %v", page, err)
	}
	m := page.Mods[0]
	if m.ID != 928708 || m.Logo != "https://img/t.png" || m.Authors[0] != "Fulano" || m.Downloads != 1234567 || m.URL != "https://x/dino" {
		t.Fatalf("mod mal convertido: %+v", m)
	}
	mods, err := c.Mods([]int{1, 2})
	if err != nil || len(mods) != 2 || mods[0].Name != "A" || mods[1].Name != "B" {
		t.Fatalf("Mods deve manter a ordem pedida: %+v %v", mods, err)
	}
}
