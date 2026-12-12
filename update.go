package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// A barra de status em si NUNCA usa a rede. Só o comando `update`, executado
// por você, consulta o GitHub.
var (
	repoSlug   = "isaahmdantas/claude-status-line-multiplataforma"
	apiBase    = "https://api.github.com"
	httpClient = &http.Client{Timeout: 90 * time.Second}
)

const maxDownload = 100 << 20 // 100 MiB

type release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

func (r release) assetURL(name string) string {
	for _, a := range r.Assets {
		if a.Name == name {
			return a.URL
		}
	}
	return ""
}

func httpGet(url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "claude-status-line-updater")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s respondeu %s", url, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, fmt.Errorf("download excede o limite de %d bytes", limit)
	}
	return b, nil
}

func fetchLatest() (release, error) {
	var rel release
	b, err := httpGet(apiBase+"/repos/"+repoSlug+"/releases/latest", 5<<20)
	if err != nil {
		return rel, fmt.Errorf("consultando o último release: %w", err)
	}
	if err := json.Unmarshal(b, &rel); err != nil || rel.TagName == "" {
		return rel, errors.New("resposta inesperada do GitHub ao consultar o último release")
	}
	return rel, nil
}

// parseSemver lê "v1.2.3" (sufixos como "-rc1" são ignorados).
func parseSemver(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// compareVersions devolve -1, 0 ou 1; ok=false se alguma versão for ilegível
// (por exemplo "dev").
func compareVersions(a, b string) (cmp int, ok bool) {
	va, oka := parseSemver(a)
	vb, okb := parseSemver(b)
	if !oka || !okb {
		return 0, false
	}
	for i := range va {
		if va[i] < vb[i] {
			return -1, true
		}
		if va[i] > vb[i] {
			return 1, true
		}
	}
	return 0, true
}

func assetName(tag string) string {
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("%s_%s_%s_%s%s", appName, tag, runtime.GOOS, runtime.GOARCH, ext)
}

func binaryName() string {
	if runtime.GOOS == "windows" {
		return appName + ".exe"
	}
	return appName
}

// installedVersion descobre a versão do binário instalado em ~/.claude.
func installedVersion() string {
	dest := installedBinary()
	if exe, err := os.Executable(); err == nil && samePath(exe, dest) {
		return version
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, dest, "--version").Output()
	if err != nil {
		return "desconhecida"
	}
	return strings.TrimSpace(string(out))
}

// doUpdate atualiza a cópia instalada para o último release. checkOnly só
// informa; force reinstala mesmo já estando na versão mais recente.
func doUpdate(current string, checkOnly, force bool, out io.Writer) error {
	rel, err := fetchLatest()
	if err != nil {
		return err
	}
	cmp, comparable := compareVersions(current, rel.TagName)
	switch {
	case !comparable && !force && !checkOnly:
		return fmt.Errorf("versão atual (%s) não é uma versão publicada; use --force para instalar %s", current, rel.TagName)
	case comparable && cmp >= 0 && !force:
		fmt.Fprintf(out, "Você já está na versão mais recente (%s).\n", current)
		return nil
	}
	if checkOnly {
		fmt.Fprintf(out, "Nova versão disponível: %s → %s\nPara atualizar: %s update\n", current, rel.TagName, appName)
		return nil
	}

	dest := installedBinary()
	if _, err := os.Stat(dest); err != nil {
		return fmt.Errorf("binário instalado não encontrado em %s; rode `%s install` primeiro", dest, appName)
	}

	name := assetName(rel.TagName)
	url, sumsURL := rel.assetURL(name), rel.assetURL("checksums.txt")
	if url == "" {
		return fmt.Errorf("o release %s não tem o arquivo %s para o seu sistema", rel.TagName, name)
	}
	if sumsURL == "" {
		return fmt.Errorf("o release %s não tem checksums.txt; atualização abortada por segurança", rel.TagName)
	}

	fmt.Fprintf(out, "Baixando %s...\n", name)
	archive, err := httpGet(url, maxDownload)
	if err != nil {
		return err
	}
	sums, err := httpGet(sumsURL, 1<<20)
	if err != nil {
		return err
	}
	if err := verifyChecksum(name, archive, sums); err != nil {
		return err
	}
	bin, err := extractBinary(name, archive)
	if err != nil {
		return err
	}

	tmp := filepath.Join(filepath.Dir(dest), ".update-"+binaryName())
	if err := os.WriteFile(tmp, bin, 0o755); err != nil {
		return err
	}
	defer os.Remove(tmp)
	if err := copyExecutable(tmp, dest); err != nil {
		return fmt.Errorf("substituindo o binário: %w", err)
	}
	fmt.Fprintf(out, "Atualizado: %s → %s\nA nova versão já vale na próxima atualização da barra.\n", current, rel.TagName)
	return nil
}

func verifyChecksum(name string, data, sums []byte) error {
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			want = strings.ToLower(f[0])
		}
	}
	if want == "" {
		return fmt.Errorf("checksum de %s não encontrado no checksums.txt", name)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		return fmt.Errorf("checksum inválido para %s (esperado %s, obtido %s); nada foi alterado", name, want, got)
	}
	return nil
}

// extractBinary extrai o executável de um .zip ou .tar.gz do release.
func extractBinary(archiveName string, data []byte) ([]byte, error) {
	want := binaryName()
	if strings.HasSuffix(archiveName, ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, err
		}
		for _, f := range zr.File {
			if !f.FileInfo().IsDir() && path.Base(f.Name) == want {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(io.LimitReader(rc, maxDownload))
			}
		}
		return nil, fmt.Errorf("%s não encontrado dentro de %s", want, archiveName)
	}
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("%s não encontrado dentro de %s", want, archiveName)
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag == tar.TypeReg && path.Base(h.Name) == want {
			return io.ReadAll(io.LimitReader(tr, maxDownload))
		}
	}
}
