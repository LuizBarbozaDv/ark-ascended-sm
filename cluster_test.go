package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClusterKey(t *testing.T) {
	taken := map[string]bool{"cluster-do-barboza": true}
	if k := clusterKeyFrom("Cluster do Barboza", taken); k != "cluster-do-barboza-2" {
		t.Fatalf("chave = %q", k)
	}
	if k := clusterKeyFrom("  Ilhas & Ragnarök!", nil); k != "ilhas-ragnarok" {
		t.Fatalf("chave = %q", k)
	}
	if _, err := normalizeClusterDir(`C:\Meus Servidores\cluster`); err == nil {
		t.Fatal("pasta com espaço devia ser recusada")
	}
}

func TestClusters(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a := NewApp(s)
	ilha, _ := s.Create(testServer("Ilha", t.TempDir(), 7777))
	center, _ := s.Create(testServer("Center", t.TempDir(), 7787))

	dir := filepath.Join(t.TempDir(), "cluster")
	c, err := a.CreateCluster("Cluster do Barboza", dir)
	if err != nil {
		t.Fatal(err)
	}
	if c.Key != "cluster-do-barboza" || c.Dir != dir {
		t.Fatalf("cluster = %+v", c)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal("a pasta do cluster devia ser criada")
	}
	if _, err := a.CreateCluster("cluster do barboza", ""); err == nil {
		t.Fatal("nome repetido devia ser recusado")
	}

	for _, id := range []string{ilha.ID, center.ID} {
		if _, err := a.SetServerCluster(id, c.ID); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := s.Get(ilha.ID)
	args := strings.Join(got.LaunchArgs(), " ")
	if !strings.Contains(args, "-clusterid=cluster-do-barboza") || !strings.Contains(args, "-ClusterDirOverride="+dir) {
		t.Fatalf("args sem o cluster: %s", args)
	}
	if v := a.ListClusters(); len(v) != 1 || len(v[0].Members) != 2 {
		t.Fatalf("membros = %+v", v)
	}

	// tirar um servidor
	if _, err := a.SetServerCluster(center.ID, ""); err != nil {
		t.Fatal(err)
	}
	got, _ = s.Get(center.ID)
	if strings.Contains(strings.Join(got.LaunchArgs(), " "), "cluster") {
		t.Fatal("servidor fora do cluster não devia ter -clusterid")
	}

	// renomear mantém a chave
	if v, err := a.UpdateCluster(c.ID, "Novo nome", dir); err != nil || v.Key != c.Key || v.Name != "Novo nome" {
		t.Fatalf("update = %+v, %v", v, err)
	}

	// apagar tira os membros
	if err := a.DeleteCluster(c.ID); err != nil {
		t.Fatal(err)
	}
	got, _ = s.Get(ilha.ID)
	if got.ClusterID != "" || len(a.ListClusters()) != 0 {
		t.Fatal("apagar o cluster devia tirar os servidores dele")
	}

	// a varredura sempre inclui os servidores cadastrados
	found := a.ScanServerFolder()
	n := 0
	for _, f := range found {
		if f.ServerID == ilha.ID || f.ServerID == center.ID {
			n++
		}
	}
	if n != 2 {
		t.Fatalf("varredura sem os cadastrados: %+v", found)
	}
}

func TestClusterLegado(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	sv := testServer("Antigo", t.TempDir(), 7777)
	sv.ClusterID = "meucluster"
	if _, err := s.Create(sv); err != nil {
		t.Fatal(err)
	}
	s.Close()

	s, err = OpenStore(dir) // reabrir cria o cluster a partir do ID digitado à mão
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cs := s.Clusters()
	if len(cs) != 1 || cs[0].Key != "meucluster" || cs[0].Dir != "" {
		t.Fatalf("clusters = %+v", cs)
	}
}
