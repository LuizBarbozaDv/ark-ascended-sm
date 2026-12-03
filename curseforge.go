package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Cliente da API oficial do CurseForge (https://docs.curseforge.com/rest-api/).
// A API exige uma chave (x-api-key), que o usuário pede ao CurseForge e cola nas
// configurações do painel. Os termos da API proíbem guardar ou fazer cache dos dados,
// então tudo é buscado na hora e nada é gravado em disco.

var cfBaseURL = "https://api.curseforge.com" // variável para os testes

const asaGameID = 83374 // ARK: Survival Ascended

// Ordenações da busca (ModsSearchSortField).
const (
	cfSortPopularity = 2
	cfSortUpdated    = 3
	cfSortName       = 4
	cfSortDownloads  = 6
	cfSortReleased   = 11
)

type CFMod struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	Summary    string   `json:"summary"`
	URL        string   `json:"url"`
	Logo       string   `json:"logo"`
	Authors    []string `json:"authors"`
	Downloads  int64    `json:"downloads"`
	Updated    string   `json:"updated"`
	Categories []string `json:"categories"`
	ClassID    int      `json:"classId"`
	Available  bool     `json:"available"`
}

type CFPage struct {
	Mods  []CFMod `json:"mods"`
	Index int     `json:"index"`
	Total int     `json:"total"`
}

type CFClass struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// formatos da API
type cfModJSON struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Summary string `json:"summary"`
	Links   struct {
		WebsiteURL string `json:"websiteUrl"`
	} `json:"links"`
	Logo *struct {
		ThumbnailURL string `json:"thumbnailUrl"`
		URL          string `json:"url"`
	} `json:"logo"`
	Authors []struct {
		Name string `json:"name"`
	} `json:"authors"`
	DownloadCount float64 `json:"downloadCount"`
	DateModified  string  `json:"dateModified"`
	Categories    []struct {
		Name string `json:"name"`
	} `json:"categories"`
	ClassID     int  `json:"classId"`
	IsAvailable bool `json:"isAvailable"`
}

func (m cfModJSON) toMod() CFMod {
	out := CFMod{ID: m.ID, Name: m.Name, Summary: m.Summary, URL: m.Links.WebsiteURL, Downloads: int64(m.DownloadCount),
		Updated: m.DateModified, ClassID: m.ClassID, Available: m.IsAvailable, Authors: []string{}, Categories: []string{}}
	if m.Logo != nil {
		out.Logo = m.Logo.ThumbnailURL
		if out.Logo == "" {
			out.Logo = m.Logo.URL
		}
	}
	for _, a := range m.Authors {
		out.Authors = append(out.Authors, a.Name)
	}
	for _, c := range m.Categories {
		out.Categories = append(out.Categories, c.Name)
	}
	return out
}

type cfClient struct {
	key  string
	http *http.Client
}

func newCFClient(key string) (*cfClient, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, errors.New(L("configure a chave da API do CurseForge nas configurações do painel",
			"set the CurseForge API key in the panel settings"))
	}
	return &cfClient{key: key, http: &http.Client{Timeout: 20 * time.Second}}, nil
}

func (c *cfClient) do(method, path string, q url.Values, body any, out any) error {
	u := cfBaseURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, u, rd)
	if err != nil {
		return err
	}
	req.Header.Set("x-api-key", c.key)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "ArkAscendedSM")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf(L("não foi possível falar com o CurseForge: %v", "could not reach CurseForge: %v"), err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusUnauthorized:
		return errors.New(L("o CurseForge recusou a chave da API (confira a chave nas configurações do painel)",
			"CurseForge rejected the API key (check the key in the panel settings)"))
	case resp.StatusCode == http.StatusNotFound:
		return errors.New(L("não encontrado no CurseForge", "not found on CurseForge"))
	case resp.StatusCode >= 300:
		return fmt.Errorf(L("o CurseForge respondeu com erro (%d)", "CurseForge returned an error (%d)"), resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Search busca mods do ASA. classID 0 = todas as seções.
func (c *cfClient) Search(query string, sort, classID, index int) (CFPage, error) {
	if sort == 0 {
		sort = cfSortPopularity
	}
	order := "desc"
	if sort == cfSortName {
		order = "asc"
	}
	q := url.Values{
		"gameId":    {strconv.Itoa(asaGameID)},
		"sortField": {strconv.Itoa(sort)},
		"sortOrder": {order},
		"pageSize":  {"30"},
		"index":     {strconv.Itoa(index)},
	}
	if s := strings.TrimSpace(query); s != "" {
		q.Set("searchFilter", s)
	}
	if classID > 0 {
		q.Set("classId", strconv.Itoa(classID))
	}
	var res struct {
		Data       []cfModJSON `json:"data"`
		Pagination struct {
			Index      int `json:"index"`
			TotalCount int `json:"totalCount"`
		} `json:"pagination"`
	}
	if err := c.do("GET", "/v1/mods/search", q, nil, &res); err != nil {
		return CFPage{}, err
	}
	page := CFPage{Mods: []CFMod{}, Index: res.Pagination.Index, Total: res.Pagination.TotalCount}
	for _, m := range res.Data {
		page.Mods = append(page.Mods, m.toMod())
	}
	return page, nil
}

// Mods devolve os detalhes dos mods pedidos, na mesma ordem dos ids.
func (c *cfClient) Mods(ids []int) ([]CFMod, error) {
	out := []CFMod{}
	if len(ids) == 0 {
		return out, nil
	}
	var res struct {
		Data []cfModJSON `json:"data"`
	}
	if err := c.do("POST", "/v1/mods", nil, map[string]any{"modIds": ids}, &res); err != nil {
		return nil, err
	}
	byID := map[int]CFMod{}
	for _, m := range res.Data {
		byID[m.ID] = m.toMod()
	}
	for _, id := range ids {
		if m, ok := byID[id]; ok {
			out = append(out, m)
		}
	}
	return out, nil
}

// Classes devolve as seções do ASA no CurseForge (Mods, Maps...).
func (c *cfClient) Classes() ([]CFClass, error) {
	q := url.Values{"gameId": {strconv.Itoa(asaGameID)}, "classesOnly": {"true"}}
	var res struct {
		Data []struct {
			ID           int    `json:"id"`
			Name         string `json:"name"`
			DisplayIndex int    `json:"displayIndex"`
		} `json:"data"`
	}
	if err := c.do("GET", "/v1/categories", q, nil, &res); err != nil {
		return nil, err
	}
	out := []CFClass{}
	for _, d := range res.Data {
		out = append(out, CFClass{ID: d.ID, Name: d.Name})
	}
	return out, nil
}

// Game confere a chave buscando o próprio jogo; devolve o nome dele.
func (c *cfClient) Game() (string, error) {
	var res struct {
		Data struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := c.do("GET", "/v1/games/"+strconv.Itoa(asaGameID), nil, nil, &res); err != nil {
		return "", err
	}
	return res.Data.Name, nil
}

// --- bindings ---

func (a *App) cf() (*cfClient, error) { return newCFClient(a.store.Config().CurseForgeKey) }

func (a *App) CFSearch(query string, sort, classID, index int) (CFPage, error) {
	c, err := a.cf()
	if err != nil {
		return CFPage{}, err
	}
	return c.Search(query, sort, classID, index)
}

func (a *App) CFMods(ids []int) ([]CFMod, error) {
	c, err := a.cf()
	if err != nil {
		return nil, err
	}
	return c.Mods(ids)
}

func (a *App) CFClasses() ([]CFClass, error) {
	c, err := a.cf()
	if err != nil {
		return nil, err
	}
	return c.Classes()
}

// CFTestKey testa uma chave antes de salvar.
func (a *App) CFTestKey(key string) (string, error) {
	c, err := newCFClient(key)
	if err != nil {
		return "", err
	}
	return c.Game()
}

// SetServerMods grava a lista (e a ordem) de mods do servidor. Pode ser feito com o
// servidor rodando: vale a partir do próximo início.
func (a *App) SetServerMods(id string, ids []int) (ServerView, error) {
	sv, err := a.server(id)
	if err != nil {
		return ServerView{}, err
	}
	parts := []string{}
	seen := map[int]bool{}
	for _, m := range ids {
		if m > 0 && !seen[m] {
			seen[m] = true
			parts = append(parts, strconv.Itoa(m))
		}
	}
	sv.Mods = strings.Join(parts, ",")
	sv, err = a.store.Update(id, sv)
	if err != nil {
		return ServerView{}, err
	}
	return a.view(sv), nil
}
