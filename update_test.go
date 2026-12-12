package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		cmp  int
		ok   bool
	}{
		{"v1.0.0", "v1.0.0", 0, true},
		{"v1.0.0", "v1.1.0", -1, true},
		{"v1.10.0", "v1.9.9", 1, true},
		{"1.2.3", "v1.2.4", -1, true},
		{"v2.0.0-rc1", "v2.0.0", 0, true},
		{"dev", "v1.0.0", 0, false},
		{"", "v1.0.0", 0, false},
	}
	for _, c := range cases {
		cmp, ok := compareVersions(c.a, c.b)
		if cmp != c.cmp || ok != c.ok {
			t.Errorf("compareVersions(%q,%q) = %d,%v; quer %d,%v", c.a, c.b, cmp, ok, c.cmp, c.ok)
		}
	}
}

// fakeArchive monta um .tar.gz ou .zip (conforme o SO de teste) com um binário.
func fakeArchive(t *testing.T, name, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	if strings.HasSuffix(name, ".zip") {
		zw := zip.NewWriter(&buf)
		w, _ := zw.Create(binaryName())
		w.Write([]byte(content))
		zw.Close()
		return buf.Bytes()
	}
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	tw.WriteHeader(&tar.Header{Name: "./" + binaryName(), Mode: 0o755, Size: int64(len(content)), Typeflag: tar.TypeReg})
	tw.Write([]byte(content))
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

// fakeGitHub sobe um servidor que imita a API de releases.
func fakeGitHub(t *testing.T, tag, binContent string, corruptSum bool) {
	t.Helper()
	name := assetName(tag)
	archive := fakeArchive(t, name, binContent)
	sum := sha256.Sum256(archive)
	hexsum := hex.EncodeToString(sum[:])
	if corruptSum {
		hexsum = strings.Repeat("0", 64)
	}
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/repos/"+repoSlug+"/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"tag_name":%q,"assets":[
		  {"name":%q,"browser_download_url":"%s/dl/%s"},
		  {"name":"checksums.txt","browser_download_url":"%s/dl/checksums.txt"}]}`,
			tag, name, srv.URL, name, srv.URL)
	})
	mux.HandleFunc("/dl/"+name, func(w http.ResponseWriter, r *http.Request) { w.Write(archive) })
	mux.HandleFunc("/dl/checksums.txt", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s *%s\n", hexsum, name)
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	old := apiBase
	apiBase = srv.URL
	t.Cleanup(func() { apiBase = old })
}

func installFake(t *testing.T, content string) {
	t.Helper()
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	src := fakeBinary(t)
	os.WriteFile(src, []byte(content), 0o755)
	if err := doInstall(src, false, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateReplacesBinary(t *testing.T) {
	installFake(t, "antigo")
	fakeGitHub(t, "v1.1.0", "novo", false)
	var out bytes.Buffer
	if err := doUpdate("v1.0.0", false, false, &out); err != nil {
		t.Fatalf("update: %v\n%s", err, out.String())
	}
	if b, _ := os.ReadFile(installedBinary()); string(b) != "novo" {
		t.Errorf("binário não foi substituído: %q", b)
	}
	if !strings.Contains(out.String(), "v1.0.0 → v1.1.0") {
		t.Errorf("saída inesperada: %s", out.String())
	}
}

func TestUpdateAlreadyLatestAndForce(t *testing.T) {
	installFake(t, "antigo")
	fakeGitHub(t, "v1.0.0", "novo", false)
	var out bytes.Buffer
	if err := doUpdate("v1.0.0", false, false, &out); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(installedBinary()); string(b) != "antigo" {
		t.Error("não deveria atualizar quando já está na última versão")
	}
	if err := doUpdate("v1.0.0", false, true, &out); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(installedBinary()); string(b) != "novo" {
		t.Error("--force deveria reinstalar")
	}
}

func TestUpdateCheckOnly(t *testing.T) {
	installFake(t, "antigo")
	fakeGitHub(t, "v1.2.0", "novo", false)
	var out bytes.Buffer
	if err := doUpdate("v1.0.0", true, false, &out); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(installedBinary()); string(b) != "antigo" {
		t.Error("--check não pode alterar nada")
	}
	if !strings.Contains(out.String(), "Nova versão disponível: v1.0.0 → v1.2.0") {
		t.Errorf("saída inesperada: %s", out.String())
	}
}

func TestUpdateRejectsBadChecksum(t *testing.T) {
	installFake(t, "antigo")
	fakeGitHub(t, "v1.1.0", "adulterado", true)
	if err := doUpdate("v1.0.0", false, false, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("deveria recusar checksum inválido, veio: %v", err)
	}
	if b, _ := os.ReadFile(installedBinary()); string(b) != "antigo" {
		t.Error("binário não pode mudar com checksum inválido")
	}
}

func TestUpdateDevVersionNeedsForce(t *testing.T) {
	installFake(t, "antigo")
	fakeGitHub(t, "v1.1.0", "novo", false)
	if err := doUpdate("dev", false, false, &bytes.Buffer{}); err == nil {
		t.Error("versão dev deveria exigir --force")
	}
	if err := doUpdate("dev", false, true, &bytes.Buffer{}); err != nil {
		t.Errorf("--force deveria funcionar: %v", err)
	}
}

func TestUpdateRequiresInstall(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	fakeGitHub(t, "v1.1.0", "novo", false)
	if err := doUpdate("v1.0.0", false, false, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "install") {
		t.Errorf("deveria pedir para instalar antes: %v", err)
	}
}
