package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// Config controla o que é exibido e como. Todos os campos são opcionais.
type Config struct {
	// Segments define quais segmentos aparecem e em qual ordem.
	Segments []string `json:"segments"`
	// Separator separa os segmentos (padrão " │ ").
	Separator string `json:"separator"`
	// Language: "pt-BR" ou "en". Vazio = detecta por LC_ALL/LANG.
	Language string `json:"language"`
	// Color: false desativa cores ANSI. Nil = ligado (exceto se NO_COLOR existir).
	Color *bool `json:"color"`
	// CacheTTLSeconds é a validade do prompt cache (300 = 5 min, 3600 = 1 h).
	CacheTTLSeconds int `json:"cache_ttl_seconds"`
	// DirStyle: "base" (só o nome da pasta) ou "full" (caminho com ~).
	DirStyle string `json:"dir_style"`
	// CtxStyle: "full" (% + barra + tokens usados/janela) ou "compact" (só %).
	CtxStyle string `json:"ctx_style"`
	// Responsive: adapta a linha à largura do terminal (nil = ligado).
	Responsive *bool `json:"responsive"`
	// MaxWidth força a largura máxima em colunas (0 = detectar o terminal).
	MaxWidth int `json:"max_width"`
	// WidthMargin: colunas reservadas ao detectar o terminal automaticamente
	// (o Claude Code usa parte da linha). Nil = 6.
	WidthMargin *int `json:"width_margin"`
	// GitAheadBehind: mostra ↑N (a enviar) e ↓N (a baixar) ao lado da branch.
	// Nil = ligado. Executa `git status` (limite de 0,8 s).
	GitAheadBehind *bool `json:"git_ahead_behind"`
	// GitDirty: mostra "*" na branch quando há alterações (executa `git status`).
	GitDirty bool `json:"git_dirty"`
}

// allSegments lista todos os segmentos conhecidos.
var allSegments = []string{
	"dir", "git", "model", "ctx", "cache",
	"five_hour", "seven_day", "cost", "cost_rate", "tokens", "duration", "lines", "version", "width",
}

func defaultConfig() Config {
	return Config{
		Segments:        []string{"dir", "git", "model", "ctx", "cache", "five_hour", "seven_day", "cost", "cost_rate", "tokens"},
		Separator:       " │ ",
		CacheTTLSeconds: 300,
		DirStyle:        "base",
		CtxStyle:        "full",
	}
}

// claudeDir devolve o diretório de configuração do Claude Code.
func claudeDir() string {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return os.TempDir()
	}
	return filepath.Join(home, ".claude")
}

func configPath() string {
	if p := os.Getenv("CLAUDE_STATUS_LINE_CONFIG"); p != "" {
		return p
	}
	return filepath.Join(claudeDir(), "claude-status-line.json")
}

// loadConfig lê o arquivo de configuração (se existir) por cima dos padrões
// e aplica as variáveis de ambiente. Erros de leitura caem nos padrões.
func loadConfig() Config {
	cfg := defaultConfig()
	if b, err := os.ReadFile(configPath()); err == nil {
		b = []byte(strings.TrimPrefix(string(b), "\xef\xbb\xbf"))
		var user Config
		if json.Unmarshal(b, &user) == nil {
			cfg = merge(cfg, user)
		}
	}
	if l := os.Getenv("CLAUDE_STATUS_LINE_LANG"); l != "" {
		cfg.Language = l
	}
	return cfg
}

func merge(base, user Config) Config {
	if len(user.Segments) > 0 {
		base.Segments = user.Segments
	}
	if user.Separator != "" {
		base.Separator = user.Separator
	}
	if user.Language != "" {
		base.Language = user.Language
	}
	if user.Color != nil {
		base.Color = user.Color
	}
	if user.CacheTTLSeconds > 0 {
		base.CacheTTLSeconds = user.CacheTTLSeconds
	}
	if user.DirStyle != "" {
		base.DirStyle = user.DirStyle
	}
	if user.CtxStyle != "" {
		base.CtxStyle = user.CtxStyle
	}
	if user.Responsive != nil {
		base.Responsive = user.Responsive
	}
	if user.MaxWidth > 0 {
		base.MaxWidth = user.MaxWidth
	}
	if user.WidthMargin != nil {
		base.WidthMargin = user.WidthMargin
	}
	if user.GitAheadBehind != nil {
		base.GitAheadBehind = user.GitAheadBehind
	}
	base.GitDirty = user.GitDirty
	return base
}

// responsive: ligado por padrão.
func (c Config) responsive() bool { return c.Responsive == nil || *c.Responsive }

// widthMargin: colunas reservadas (padrão 6).
func (c Config) widthMargin() int {
	if c.WidthMargin != nil && *c.WidthMargin >= 0 {
		return *c.WidthMargin
	}
	return 6
}

// aheadBehind: ligado por padrão.
func (c Config) aheadBehind() bool { return c.GitAheadBehind == nil || *c.GitAheadBehind }

// colorEnabled aplica a precedência: NO_COLOR > config > padrão (ligado).
func (c Config) colorEnabled() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	if c.Color != nil {
		return *c.Color
	}
	return true
}

// lang devolve "pt" ou "en".
func (c Config) lang() string {
	l := strings.ToLower(c.Language)
	if l == "" {
		l = strings.ToLower(os.Getenv("LC_ALL"))
		if l == "" {
			l = strings.ToLower(os.Getenv("LANG"))
		}
	}
	if strings.HasPrefix(l, "pt") {
		return "pt"
	}
	return "en"
}
