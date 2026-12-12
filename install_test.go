package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeBinary cria um "executável" de mentira para ser copiado.
func fakeBinary(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "origem-bin")
	if err := os.WriteFile(p, []byte("binario"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func readJSON(t *testing.T, p string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("JSON inválido: %v\n%s", err, b)
	}
	return m
}

func TestInstallFresh(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	var out bytes.Buffer
	if err := doInstall(fakeBinary(t), false, &out); err != nil {
		t.Fatalf("install: %v", err)
	}
	if _, err := os.Stat(installedBinary()); err != nil {
		t.Errorf("binário não foi copiado: %v", err)
	}
	sl := readJSON(t, filepath.Join(dir, "settings.json"))["statusLine"].(map[string]any)
	if sl["type"] != "command" || !strings.Contains(sl["command"].(string), appName) {
		t.Errorf("statusLine incorreta: %v", sl)
	}
}

func TestInstallPreservesSettingsAndBacksUp(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	orig := `{"theme":"dark","permissions":{"allow":["Bash(ls)"]}}`
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(orig), 0o644)

	if err := doInstall(fakeBinary(t), false, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	got := readJSON(t, filepath.Join(dir, "settings.json"))
	if got["theme"] != "dark" || got["permissions"] == nil || got["statusLine"] == nil {
		t.Errorf("configurações existentes perdidas: %v", got)
	}
	baks, _ := filepath.Glob(filepath.Join(dir, "settings.json.bak-*"))
	if len(baks) != 1 {
		t.Fatalf("esperava 1 backup, achei %d", len(baks))
	}
	if b, _ := os.ReadFile(baks[0]); string(b) != orig {
		t.Errorf("backup diferente do original: %s", b)
	}
}

func TestInstallRefusesForeignStatusLine(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	os.WriteFile(filepath.Join(dir, "settings.json"),
		[]byte(`{"statusLine":{"type":"command","command":"outra-coisa"}}`), 0o644)

	if err := doInstall(fakeBinary(t), false, &bytes.Buffer{}); err == nil {
		t.Fatal("deveria recusar sem --force")
	}
	if cmd := readJSON(t, filepath.Join(dir, "settings.json"))["statusLine"].(map[string]any)["command"]; cmd != "outra-coisa" {
		t.Errorf("settings foi alterado sem --force: %v", cmd)
	}
	if err := doInstall(fakeBinary(t), true, &bytes.Buffer{}); err != nil {
		t.Fatalf("com --force deveria funcionar: %v", err)
	}
}

func TestInstallInvalidSettingsUntouched(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	p := filepath.Join(dir, "settings.json")
	os.WriteFile(p, []byte("{quebrado"), 0o644)
	if err := doInstall(fakeBinary(t), false, &bytes.Buffer{}); err == nil {
		t.Fatal("JSON inválido deveria falhar")
	}
	if b, _ := os.ReadFile(p); string(b) != "{quebrado" {
		t.Errorf("arquivo inválido não deveria ser alterado: %s", b)
	}
}

func TestReinstallOverwritesBinary(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	for i := 0; i < 2; i++ {
		if err := doInstall(fakeBinary(t), false, &bytes.Buffer{}); err != nil {
			t.Fatalf("instalação %d: %v", i+1, err)
		}
	}
}

func TestUninstall(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"theme":"dark"}`), 0o644)
	doInstall(fakeBinary(t), false, &bytes.Buffer{})
	if err := doUninstall(&bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	got := readJSON(t, filepath.Join(dir, "settings.json"))
	if _, ok := got["statusLine"]; ok || got["theme"] != "dark" {
		t.Errorf("uninstall incorreto: %v", got)
	}
	if _, err := os.Stat(installedBinary()); err == nil {
		t.Error("binário deveria ter sido removido")
	}
}

func TestCommandForQuotesSpaces(t *testing.T) {
	// Monta o caminho com o separador nativo (no Linux/macOS "\" não é separador).
	sep := string(filepath.Separator)
	withSpace := strings.Join([]string{"C:", "Users", "Maria Silva", ".claude", "x.exe"}, sep)
	if got := commandFor(withSpace); got != `"C:/Users/Maria Silva/.claude/x.exe"` {
		t.Errorf("got %s", got)
	}
	if got := commandFor("/home/u/.claude/x"); got != "/home/u/.claude/x" {
		t.Errorf("got %s", got)
	}
}

func TestInitConfig(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	t.Setenv("CLAUDE_STATUS_LINE_CONFIG", "")
	if err := doInitConfig(false, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if err := doInitConfig(false, &bytes.Buffer{}); err == nil {
		t.Error("não deveria sobrescrever sem --force")
	}
	if cfg := loadConfig(); cfg.CacheTTLSeconds != 300 || len(cfg.Segments) == 0 {
		t.Errorf("config de exemplo inválida: %+v", cfg)
	}
}
