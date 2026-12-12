// claude-status-line: status line para o Claude Code, multiplataforma.
//
// O Claude Code executa este programa e envia um JSON por stdin; o texto
// impresso em stdout vira a barra de status. Veja README.md.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// version é preenchida no build: -ldflags "-X main.version=v1.0.0".
var version = "dev"

const demoJSON = `{
  "session_id": "demo",
  "version": "2.1.0",
  "model": {"id": "claude-opus-5-5", "display_name": "Opus 5.5"},
  "workspace": {"current_dir": "%s"},
  "context_window": {
    "used_percentage": 42,
    "context_window_size": 200000,
    "total_input_tokens": 182000,
    "total_output_tokens": 41500,
    "current_usage": {"input_tokens": 41000, "cache_read_input_tokens": 41200, "cache_creation_input_tokens": 1300}
  },
  "rate_limits": {
    "five_hour": {"used_percentage": 23, "resets_at": %d},
    "seven_day": {"used_percentage": 61, "resets_at": %d}
  },
  "cost": {"total_cost_usd": 1.23, "total_duration_ms": 1800000, "total_lines_added": 120, "total_lines_removed": 30}
}`

const usage = `claude-status-line %s

Uso: configure no settings.json do Claude Code:
  "statusLine": { "type": "command", "command": "/caminho/claude-status-line" }

Opções:
  install        copia o binário para ~/.claude e registra a statusLine no settings.json
                 (--force substitui uma statusLine existente de outra ferramenta)
  update         atualiza o binário instalado para o último release do GitHub
                 (--check só verifica; --force reinstala mesmo na versão mais recente)
  uninstall      remove a statusLine e o binário instalado
  init-config    cria um arquivo de configuração de exemplo (--force sobrescreve)
  --demo      imprime um exemplo com dados fictícios
  --width     mostra a largura do terminal detectada (diagnóstico do modo responsivo)
  --version   mostra a versão
  --help      mostra esta ajuda

Documentação: README.md
`

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--version", "-v", "version":
			fmt.Println(version)
			return
		case "--help", "-h", "help":
			fmt.Printf(usage, version)
			return
		case "install", "uninstall", "init-config", "update":
			os.Exit(runCommand(os.Args[1], os.Args[2:]))
		case "--width", "width":
			w := detectWidth(loadConfig())
			if w.Cols == 0 {
				fmt.Println("largura do terminal: desconhecida (a linha não será adaptada)")
			} else {
				fmt.Printf("largura do terminal: %d colunas (fonte: %s)\n", w.Cols, w.Source)
			}
			return
		case "--demo", "demo":
			wd, _ := os.Getwd()
			now := time.Now()
			raw := fmt.Sprintf(demoJSON, strings.ReplaceAll(wd, `\`, `\\`),
				now.Add(2*time.Hour+10*time.Minute).Unix(), now.Add(3*24*time.Hour).Unix())
			fmt.Println(run([]byte(raw), false))
			return
		}
	}
	if len(os.Args) > 1 { // argumento desconhecido: provavelmente um comando digitado errado
		fmt.Fprintf(os.Stderr, "comando desconhecido: %q\n\n", os.Args[1])
		fmt.Fprintf(os.Stderr, usage, version)
		os.Exit(2)
	}
	if fi, err := os.Stdin.Stat(); err == nil && fi.Mode()&os.ModeCharDevice != 0 {
		// Rodado direto num terminal (sem JSON no stdin): mostra a ajuda em vez de travar.
		fmt.Printf(usage, version)
		return
	}
	raw, _ := io.ReadAll(os.Stdin)
	fmt.Println(run(raw, true))
}

// run monta a linha de status. Nunca falha: entrada inválida resulta em uma
// linha mínima, para não atrapalhar a sessão do Claude Code.
func run(raw []byte, persist bool) string {
	in, _ := parseInput(raw)
	cfg := loadConfig()
	now := time.Now()

	width := detectWidth(cfg)
	r := &renderer{
		in:    in,
		cfg:   cfg,
		now:   now,
		lbl:   i18n[cfg.lang()],
		color: cfg.colorEnabled(),
		width: width,
	}

	if wantsSegment(cfg, "cache") {
		if tokens := r.cacheTokens(); tokens > 0 {
			st := loadState()
			last, changed := touchCache(st, in.SessionID, tokens, now)
			r.cacheLast = last
			if changed && persist {
				saveState(st)
			}
		}
	}
	return r.renderFit(availableWidth(cfg, width))
}

func wantsSegment(cfg Config, name string) bool {
	for _, s := range cfg.Segments {
		if strings.TrimSpace(s) == name {
			return true
		}
	}
	return false
}

// runCommand executa os subcomandos de instalação e devolve o código de saída.
func runCommand(cmd string, args []string) int {
	force, check := false, false
	for _, a := range args {
		switch a {
		case "--force", "-f":
			force = true
		case "--check":
			check = true
		}
	}
	var err error
	switch cmd {
	case "install":
		var exe string
		if exe, err = os.Executable(); err == nil {
			err = doInstall(exe, force, os.Stdout)
		}
	case "update":
		err = doUpdate(installedVersion(), check, force, os.Stdout)
	case "uninstall":
		err = doUninstall(os.Stdout)
	case "init-config":
		err = doInitConfig(force, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 1
	}
	return 0
}
