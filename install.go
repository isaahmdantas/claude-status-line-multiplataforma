package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	appName     = "claude-status-line"
	exampleConf = `{
  "segments": ["dir", "git", "model", "ctx", "cache", "five_hour", "seven_day", "cost", "cost_rate", "tokens"],
  "separator": " │ ",
  "language": "pt-BR",
  "cache_ttl_seconds": 300,
  "dir_style": "base",
  "ctx_style": "full",
  "responsive": true,
  "git_ahead_behind": true,
  "git_dirty": false
}
`
)

func settingsPath() string { return filepath.Join(claudeDir(), "settings.json") }

func installedBinary() string {
	name := appName
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(claudeDir(), appName, name)
}

// commandFor monta o valor de "command" do settings.json. Usa barras normais
// (funcionam no Windows) e aspas quando o caminho tem espaços.
func commandFor(bin string) string {
	p := filepath.ToSlash(bin)
	if strings.ContainsAny(p, " \t") {
		return `"` + p + `"`
	}
	return p
}

// doInstall copia o executável atual para ~/.claude/claude-status-line/ e
// registra a status line no settings.json (com backup do arquivo original).
func doInstall(src string, force bool, out io.Writer) error {
	dest := installedBinary()
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if !samePath(src, dest) {
		if err := copyExecutable(src, dest); err != nil {
			return fmt.Errorf("copiando binário: %w", err)
		}
	}
	fmt.Fprintf(out, "Binário instalado em %s\n", dest)

	settings, existed, err := readSettings()
	if err != nil {
		return err
	}
	if cur, ok := settings["statusLine"].(map[string]any); ok {
		c, _ := cur["command"].(string)
		if c != "" && !strings.Contains(c, appName) && !force {
			return fmt.Errorf("já existe outra statusLine configurada (%s).\n"+
				"Use `%s install --force` para substituí-la (um backup do settings.json será criado)", c, appName)
		}
	}
	settings["statusLine"] = map[string]any{"type": "command", "command": commandFor(dest)}
	if existed {
		bak := fmt.Sprintf("%s.bak-%s", settingsPath(), time.Now().Format("20060102-150405"))
		if err := copyFile(settingsPath(), bak, 0o600); err != nil {
			return fmt.Errorf("criando backup: %w", err)
		}
		fmt.Fprintf(out, "Backup do settings.json: %s\n", bak)
	}
	if err := writeSettings(settings); err != nil {
		return err
	}
	fmt.Fprintf(out, "statusLine registrada em %s\nReinicie o Claude Code para ver a barra.\n", settingsPath())
	fmt.Fprintf(out, "\nPara atualizar depois, rode:\n  %s update\n", dest)
	return nil
}

// doUninstall remove a statusLine (se for a nossa) e o binário instalado.
func doUninstall(out io.Writer) error {
	settings, existed, err := readSettings()
	if err != nil {
		return err
	}
	if existed {
		if cur, ok := settings["statusLine"].(map[string]any); ok {
			if c, _ := cur["command"].(string); strings.Contains(c, appName) {
				delete(settings, "statusLine")
				if err := writeSettings(settings); err != nil {
					return err
				}
				fmt.Fprintln(out, "statusLine removida do settings.json")
			} else {
				fmt.Fprintln(out, "A statusLine configurada não é a desta ferramenta; settings.json mantido.")
			}
		}
	}
	_ = os.RemoveAll(filepath.Dir(installedBinary()))
	_ = os.Remove(statePath())
	fmt.Fprintln(out, "Binário e estado do cache removidos. O arquivo de configuração (se existir) foi mantido.")
	return nil
}

func doInitConfig(force bool, out io.Writer) error {
	p := configPath()
	if _, err := os.Stat(p); err == nil && !force {
		return fmt.Errorf("%s já existe (use --force para sobrescrever)", p)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, []byte(exampleConf), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(out, "Configuração de exemplo criada em %s\n", p)
	return nil
}

func readSettings() (map[string]any, bool, error) {
	b, err := os.ReadFile(settingsPath())
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	s := map[string]any{}
	if len(strings.TrimSpace(string(b))) == 0 {
		return s, true, nil
	}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\xef\xbb\xbf")), &s); err != nil {
		return nil, true, fmt.Errorf("%s não é um JSON válido (%v); nada foi alterado", settingsPath(), err)
	}
	return s, true, nil
}

func writeSettings(s map[string]any) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if err := os.MkdirAll(claudeDir(), 0o755); err != nil {
		return err
	}
	tmp := settingsPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, settingsPath())
}

func samePath(a, b string) bool {
	fa, err1 := os.Stat(a)
	fb, err2 := os.Stat(b)
	return err1 == nil && err2 == nil && os.SameFile(fa, fb)
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// copyExecutable copia o binário. No Windows um .exe em uso não pode ser
// sobrescrito, então renomeia o antigo antes (ele é limpo na próxima vez).
func copyExecutable(src, dst string) error {
	if _, err := os.Stat(dst); err == nil {
		old := dst + ".old"
		_ = os.Remove(old)
		if err := os.Rename(dst, old); err != nil {
			return err
		}
		defer os.Remove(old)
	}
	if err := copyFile(src, dst, 0o755); err != nil {
		return err
	}
	if runtime.GOOS == "darwin" { // por segurança: remove quarentena do Gatekeeper
		_ = exec.Command("xattr", "-d", "com.apple.quarantine", dst).Run()
	}
	return nil
}
