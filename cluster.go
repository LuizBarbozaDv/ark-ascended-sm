package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Cluster de servidores do ASA. Os servidores de um cluster sobem com o mesmo
// -clusterid=<Key> e o mesmo -ClusterDirOverride=<Dir>: é por essa pasta comum que os
// jogadores levam personagem, dinos e itens de um mapa para outro (obelisco, terminal).
type Cluster struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Key       string    `json:"key"` // valor do -clusterid (não muda depois de criado)
	Dir       string    `json:"dir"` // pasta compartilhada; vazio = cada servidor usa a própria
	CreatedAt time.Time `json:"createdAt"`
}

type ClusterView struct {
	Cluster
	Members []string `json:"members"` // ids dos servidores
}

// FoundServer é uma instalação do ASA achada na pasta de servidores (ou já cadastrada).
type FoundServer struct {
	Dir        string `json:"dir"`
	Folder     string `json:"folder"`
	Installed  bool   `json:"installed"` // tem o ArkAscendedServer.exe
	ServerID   string `json:"serverId"`  // vazio = ainda não cadastrado no painel
	ServerName string `json:"serverName"`
}

var (
	reClusterKeyBad = regexp.MustCompile(`[^a-z0-9]+`)
	reClusterDir    = regexp.MustCompile(`^[^?"\s]+$`)
)

// clusterKeyFrom gera um -clusterid a partir do nome: "Cluster do Barboza" → cluster-do-barboza.
func clusterKeyFrom(name string, taken map[string]bool) string {
	base := strings.Trim(reClusterKeyBad.ReplaceAllString(strings.ToLower(foldAccents(name)), "-"), "-")
	if base == "" {
		base = "cluster"
	}
	key := base
	for i := 2; taken[key]; i++ {
		key = base + "-" + strconv.Itoa(i)
	}
	return key
}

func foldAccents(s string) string {
	r := strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "ê", "e", "è", "e", "í", "i", "ì", "i",
		"ó", "o", "ô", "o", "õ", "o", "ò", "o", "ú", "u", "ü", "u", "ù", "u", "ç", "c", "ñ", "n",
		"ö", "o", "ë", "e", "ï", "i", "î", "i", "û", "u", "å", "a")
	return r.Replace(s)
}

// DefaultClusterDir: C:\ARKServers\clusters\<chave>.
func DefaultClusterDir(key string) string {
	return filepath.Join(InstallRoot(), "clusters", key)
}

func normalizeClusterDir(dir string) (string, error) {
	dir = strings.Trim(strings.TrimSpace(dir), `"`)
	if dir == "" {
		return "", nil
	}
	dir = filepath.Clean(dir)
	if !filepath.IsAbs(dir) {
		return "", errors.New(L("informe o caminho completo da pasta do cluster", "enter the full path of the cluster folder"))
	}
	// o ARK lê o valor direto da linha de comando: espaço ou aspas cortariam o caminho
	if !reClusterDir.MatchString(dir) {
		return "", errors.New(L("a pasta do cluster não pode ter espaços, aspas nem '?'", "the cluster folder can't contain spaces, quotes or '?'"))
	}
	return dir, nil
}

// --- bindings ---

func (a *App) ListClusters() []ClusterView {
	members := map[string][]string{}
	for _, sv := range a.store.List() {
		if sv.ClusterID != "" {
			members[sv.ClusterID] = append(members[sv.ClusterID], sv.ID)
		}
	}
	out := []ClusterView{}
	for _, c := range a.store.Clusters() {
		m := members[c.Key]
		if m == nil {
			m = []string{}
		}
		out = append(out, ClusterView{Cluster: c, Members: m})
	}
	return out
}

// CreateCluster cria um cluster. Sem pasta, usa C:\ARKServers\clusters\<chave>.
func (a *App) CreateCluster(name, dir string) (ClusterView, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return ClusterView{}, errors.New(L("dê um nome ao cluster", "give the cluster a name"))
	}
	taken := map[string]bool{}
	for _, c := range a.store.Clusters() {
		taken[c.Key] = true
		if strings.EqualFold(c.Name, name) {
			return ClusterView{}, fmt.Errorf(L("já existe um cluster chamado %q", "a cluster named %q already exists"), c.Name)
		}
	}
	c := Cluster{ID: newID(), Name: name, Key: clusterKeyFrom(name, taken), CreatedAt: time.Now()}
	d, err := normalizeClusterDir(dir)
	if err != nil {
		return ClusterView{}, err
	}
	if d == "" {
		d = DefaultClusterDir(c.Key)
	}
	c.Dir = d
	if err := os.MkdirAll(c.Dir, 0o755); err != nil {
		return ClusterView{}, fmt.Errorf(L("não foi possível criar a pasta do cluster: %w", "couldn't create the cluster folder: %w"), err)
	}
	if err := a.store.CreateCluster(c); err != nil {
		return ClusterView{}, err
	}
	return ClusterView{Cluster: c, Members: []string{}}, nil
}

// UpdateCluster renomeia o cluster ou troca a pasta compartilhada (vale no próximo início
// de cada servidor). A chave (-clusterid) não muda.
func (a *App) UpdateCluster(id, name, dir string) (ClusterView, error) {
	c, ok := a.store.Cluster(id)
	if !ok {
		return ClusterView{}, errNotFound
	}
	if name = strings.TrimSpace(name); name != "" {
		c.Name = name
	}
	d, err := normalizeClusterDir(dir)
	if err != nil {
		return ClusterView{}, err
	}
	if d != "" {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return ClusterView{}, fmt.Errorf(L("não foi possível criar a pasta do cluster: %w", "couldn't create the cluster folder: %w"), err)
		}
	}
	c.Dir = d
	if err := a.store.UpdateCluster(c); err != nil {
		return ClusterView{}, err
	}
	for _, v := range a.ListClusters() {
		if v.ID == id {
			return v, nil
		}
	}
	return ClusterView{Cluster: c, Members: []string{}}, nil
}

// DeleteCluster apaga o cluster do painel e tira os servidores dele. A pasta compartilhada
// (com os uploads dos jogadores) não é apagada.
func (a *App) DeleteCluster(id string) error {
	c, ok := a.store.Cluster(id)
	if !ok {
		return errNotFound
	}
	return a.store.DeleteCluster(c)
}

// SetServerCluster põe o servidor no cluster (clusterID vazio = tira de qualquer cluster).
// Pode ser feito com o servidor rodando: vale a partir do próximo início.
func (a *App) SetServerCluster(serverID, clusterID string) (ServerView, error) {
	if _, err := a.server(serverID); err != nil {
		return ServerView{}, err
	}
	key := ""
	if clusterID != "" {
		c, ok := a.store.Cluster(clusterID)
		if !ok {
			return ServerView{}, errNotFound
		}
		key = c.Key
	}
	if err := a.store.SetServerClusterKey(serverID, key); err != nil {
		return ServerView{}, err
	}
	sv, _ := a.store.Get(serverID)
	return a.view(sv), nil
}

// ScanServerFolder procura instalações do ASA nas subpastas de C:\ARKServers e junta com os
// servidores já cadastrados (que podem estar em outra pasta).
func (a *App) ScanServerFolder() []FoundServer {
	byDir := map[string]*FoundServer{}
	key := func(dir string) string { return strings.ToLower(filepath.Clean(dir)) }
	if entries, err := os.ReadDir(InstallRoot()); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			dir := filepath.Join(InstallRoot(), e.Name())
			probe := Server{InstallDir: dir}
			if probe.Installed() {
				byDir[key(dir)] = &FoundServer{Dir: dir, Folder: e.Name(), Installed: true}
			}
		}
	}
	for _, sv := range a.store.List() {
		f, ok := byDir[key(sv.InstallDir)]
		if !ok {
			f = &FoundServer{Dir: sv.InstallDir, Folder: filepath.Base(sv.InstallDir), Installed: sv.Installed()}
			byDir[key(sv.InstallDir)] = f
		}
		f.ServerID, f.ServerName = sv.ID, sv.Name
	}
	out := make([]FoundServer, 0, len(byDir))
	for _, f := range byDir {
		out = append(out, *f)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Folder) < strings.ToLower(out[j].Folder) })
	return out
}
