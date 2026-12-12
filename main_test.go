package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

var t0 = time.Unix(1_800_000_000, 0)

func newRenderer(t *testing.T, raw string, mutate func(*Config)) *renderer {
	t.Helper()
	in, err := parseInput([]byte(raw))
	if err != nil {
		t.Fatalf("parseInput: %v", err)
	}
	cfg := defaultConfig()
	cfg.Language = "pt-BR"
	off := false
	cfg.Color = &off
	if mutate != nil {
		mutate(&cfg)
	}
	return &renderer{in: in, cfg: cfg, now: t0, lbl: i18n[cfg.lang()], color: cfg.colorEnabled()}
}

func TestFmtDuration(t *testing.T) {
	cases := map[time.Duration]string{
		42 * time.Second:                      "42s",
		3*time.Minute + 12*time.Second:        "3m12s",
		2*time.Hour + 5*time.Minute:           "2h05m",
		3*24*time.Hour + 4*time.Hour:          "3d4h",
		-5 * time.Second:                      "0s",
		59*time.Second + 600*time.Millisecond: "1m00s",
	}
	for d, want := range cases {
		if got := fmtDuration(d); got != want {
			t.Errorf("fmtDuration(%v) = %q, quer %q", d, got, want)
		}
	}
}

func TestFmtTokens(t *testing.T) {
	cases := map[int64]string{950: "950", 12345: "12.3k", 1_250_000: "1.2M"}
	for n, want := range cases {
		if got := fmtTokens(n); got != want {
			t.Errorf("fmtTokens(%d) = %q, quer %q", n, got, want)
		}
	}
}

func TestFlexTime(t *testing.T) {
	for _, raw := range []string{
		`{"resets_at": 1800003600}`,
		`{"resets_at": 1800003600000}`,
		`{"resets_at": "1800003600"}`,
		`{"resets_at": "2027-01-15T09:00:00Z"}`,
	} {
		in, err := parseInput([]byte(`{"rate_limits":{"five_hour":` + raw + `}}`))
		if err != nil || in.RateLimits.FiveHour == nil || in.RateLimits.FiveHour.ResetsAt.IsZero() {
			t.Errorf("não interpretou %s (err=%v)", raw, err)
		}
	}
	in, _ := parseInput([]byte(`{"rate_limits":{"five_hour":{"resets_at":null}}}`))
	if !in.RateLimits.FiveHour.ResetsAt.IsZero() {
		t.Error("null deveria virar zero")
	}
}

func TestInputInvalidOrEmpty(t *testing.T) {
	if _, err := parseInput([]byte("")); err != nil {
		t.Errorf("entrada vazia não deve dar erro: %v", err)
	}
	if _, err := parseInput([]byte("{lixo")); err == nil {
		t.Error("JSON inválido deveria dar erro")
	}
	if _, err := parseInput([]byte("\xef\xbb\xbf{}")); err != nil {
		t.Errorf("BOM deveria ser aceito: %v", err)
	}
	r := newRenderer(t, `{}`, nil)
	if got := r.render(); got != "claude" {
		t.Errorf("sem dados deveria imprimir fallback, veio %q", got)
	}
}

func TestRenderFull(t *testing.T) {
	raw := `{
	  "session_id":"s1",
	  "model":{"id":"claude-opus-5-5","display_name":"Opus 5.5"},
	  "workspace":{"current_dir":"/tmp/meu-projeto"},
	  "context_window":{"used_percentage":42.4},
	  "rate_limits":{
	    "five_hour":{"used_percentage":23,"resets_at":1800007800},
	    "seven_day":{"used_percentage":81,"resets_at":1800259200}},
	  "cost":{"total_cost_usd":1.234}
	}`
	r := newRenderer(t, raw, nil)
	got := r.render()
	for _, want := range []string{"meu-projeto", "Opus 5.5", "ctx 42%", "5h 23% reseta 2h10m", "7d 81% reseta 3d0h", "$1.23"} {
		if !strings.Contains(got, want) {
			t.Errorf("faltou %q em %q", want, got)
		}
	}
}

func TestRenderEnglishAndSegmentsOrder(t *testing.T) {
	raw := `{"context_window":{"used_percentage":10},"cost":{"total_cost_usd":2}}`
	r := newRenderer(t, raw, func(c *Config) {
		c.Language = "en"
		c.Segments = []string{"cost", "ctx"}
		c.Separator = " | "
	})
	if got, want := r.render(), "$2.00 | ctx 10% █░░░░░"; got != want {
		t.Errorf("got %q, quer %q", got, want)
	}
}

func TestColorOutput(t *testing.T) {
	raw := `{"context_window":{"used_percentage":90}}`
	r := newRenderer(t, raw, func(c *Config) { on := true; c.Color = &on; c.Segments = []string{"ctx"} })
	if got := r.render(); !strings.Contains(got, "\x1b[38;5;203m90%") {
		t.Errorf("90%% deveria ser vermelho: %q", got)
	}
	t.Setenv("NO_COLOR", "1")
	if r.cfg.colorEnabled() {
		t.Error("NO_COLOR deveria desativar cores")
	}
}

func TestCacheSegment(t *testing.T) {
	raw := `{"context_window":{"current_usage":{"cache_read_input_tokens":40000,"cache_creation_input_tokens":2300}}}`
	r := newRenderer(t, raw, func(c *Config) { c.Segments = []string{"cache"} })

	r.cacheLast = t0.Add(-100 * time.Second)
	if got, want := r.render(), "cache 42.3k expira 3m20s"; got != want {
		t.Errorf("got %q, quer %q", got, want)
	}
	r.cacheLast = t0.Add(-400 * time.Second)
	if got, want := r.render(), "cache 42.3k ⚠ expirado"; got != want {
		t.Errorf("got %q, quer %q", got, want)
	}
	r.cfg.CacheTTLSeconds = 3600
	if got := r.render(); !strings.Contains(got, "expira 53m20s") {
		t.Errorf("TTL de 1h não aplicado: %q", got)
	}
	r.in.ContextWindow.CurrentUsage = nil
	if got := r.segCache(); got != "" {
		t.Errorf("sem cache não deve exibir segmento: %q", got)
	}
}

func TestTouchCache(t *testing.T) {
	st := cacheState{}
	last, changed := touchCache(st, "a", 1000, t0)
	if !changed || !last.Equal(t0) {
		t.Fatalf("primeira chamada deveria registrar: %v %v", last, changed)
	}
	// Mesma quantidade de tokens depois: relógio NÃO reinicia.
	last, changed = touchCache(st, "a", 1000, t0.Add(2*time.Minute))
	if changed || !last.Equal(t0) {
		t.Errorf("tokens iguais não devem reiniciar o relógio: %v %v", last, changed)
	}
	// Tokens mudaram: nova chamada à API, reinicia.
	later := t0.Add(3 * time.Minute)
	last, changed = touchCache(st, "a", 1500, later)
	if !changed || !last.Equal(later) {
		t.Errorf("tokens diferentes devem reiniciar: %v %v", last, changed)
	}
	// Limpeza de sessões com mais de 24 h.
	st["velha"] = cacheEntry{CacheTokens: 1, LastSeenUnix: t0.Add(-48 * time.Hour).Unix()}
	touchCache(st, "a", 1500, later)
	if _, ok := st["velha"]; ok {
		t.Error("sessão antiga deveria ser removida")
	}
}

func TestStatePersistence(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	st := loadState()
	touchCache(st, "x", 7, t0)
	saveState(st)
	again := loadState()
	if again["x"].CacheTokens != 7 {
		t.Errorf("estado não persistiu: %+v", again)
	}
}

func TestGitBranch(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(sub, 0o755)
	write := func(p, s string) { os.WriteFile(p, []byte(s), 0o644) }

	write(filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/feature/x\n")
	if got := gitBranch(sub); got != "feature/x" {
		t.Errorf("branch = %q", got)
	}
	write(filepath.Join(root, ".git", "HEAD"), "0123456789abcdef0123456789abcdef01234567\n")
	if got := gitBranch(sub); got != "0123456" {
		t.Errorf("HEAD destacado = %q", got)
	}
	if got := gitBranch(t.TempDir()); got != "" {
		t.Errorf("fora de repo deveria ser vazio, veio %q", got)
	}

	// Worktree: .git é um arquivo apontando para outro diretório.
	wt := t.TempDir()
	real := filepath.Join(t.TempDir(), "wtgit")
	os.MkdirAll(real, 0o755)
	write(filepath.Join(real, "HEAD"), "ref: refs/heads/wt\n")
	write(filepath.Join(wt, ".git"), "gitdir: "+real+"\n")
	if got := gitBranch(wt); got != "wt" {
		t.Errorf("worktree = %q", got)
	}
}

func TestConfigMergeAndFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", dir)
	t.Setenv("CLAUDE_STATUS_LINE_CONFIG", "")
	os.WriteFile(filepath.Join(dir, "claude-status-line.json"),
		[]byte("\xef\xbb\xbf"+`{"segments":["model"],"cache_ttl_seconds":3600,"language":"pt-BR","git_dirty":true}`), 0o644)
	cfg := loadConfig()
	if len(cfg.Segments) != 1 || cfg.CacheTTLSeconds != 3600 || cfg.lang() != "pt" || !cfg.GitDirty {
		t.Errorf("config não aplicada: %+v", cfg)
	}
	if cfg.Separator != " │ " {
		t.Errorf("separador padrão perdido: %q", cfg.Separator)
	}

	os.WriteFile(filepath.Join(dir, "claude-status-line.json"), []byte("{quebrado"), 0o644)
	if cfg := loadConfig(); len(cfg.Segments) != len(defaultConfig().Segments) {
		t.Error("config inválida deveria cair nos padrões")
	}
}

func TestLangDetection(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LANG", "pt_BR.UTF-8")
	if (Config{}).lang() != "pt" {
		t.Error("LANG pt_BR deveria dar pt")
	}
	t.Setenv("LANG", "en_US.UTF-8")
	if (Config{}).lang() != "en" {
		t.Error("LANG en_US deveria dar en")
	}
}

func TestRunNeverFails(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	for _, raw := range []string{"", "{lixo", "null", "[]", `{"model":42}`} {
		if got := run([]byte(raw), false); got == "" {
			t.Errorf("run(%q) devolveu vazio", raw)
		}
	}
}

// Garante que todo nome em allSegments é tratado por segment() e que os
// padrões só usam nomes conhecidos.
func TestAllSegmentsImplemented(t *testing.T) {
	raw := `{
	  "version":"2.1.0","model":{"display_name":"Opus"},
	  "workspace":{"current_dir":"/tmp/x"},
	  "context_window":{"used_percentage":10,"total_input_tokens":1200,"total_output_tokens":300,"current_usage":{"cache_read_input_tokens":5}},
	  "rate_limits":{"five_hour":{"used_percentage":1},"seven_day":{"used_percentage":2}},
	  "cost":{"total_cost_usd":1,"total_duration_ms":60000,"total_lines_added":1,"total_lines_removed":2}
	}`
	r := newRenderer(t, raw, nil)
	r.cacheLast = t0
	known := map[string]bool{}
	for _, name := range allSegments {
		known[name] = true
		if name == "git" { // depende de estar dentro de um repositório
			continue
		}
		if r.segment(name) == "" {
			t.Errorf("segmento %q não produziu saída", name)
		}
	}
	for _, name := range defaultConfig().Segments {
		if !known[name] {
			t.Errorf("padrão usa segmento desconhecido %q", name)
		}
	}
}

func TestCtxFullStyle(t *testing.T) {
	raw := `{"context_window":{"used_percentage":13,"context_window_size":1000000,
	  "current_usage":{"input_tokens":1000,"cache_read_input_tokens":131000,"cache_creation_input_tokens":800}}}`
	r := newRenderer(t, raw, func(c *Config) { c.Segments = []string{"ctx"} })
	if got, want := r.render(), "ctx 13% █░░░░░ 132.8k/1M"; got != want {
		t.Errorf("got %q, quer %q", got, want)
	}
	r.cfg.CtxStyle = "compact"
	if got, want := r.render(), "ctx 13%"; got != want {
		t.Errorf("compact: got %q, quer %q", got, want)
	}
}

func TestCtxBarAndFallback(t *testing.T) {
	r := newRenderer(t, `{"context_window":{"used_percentage":100,"context_window_size":200000}}`,
		func(c *Config) { c.Segments = []string{"ctx"} })
	// Sem current_usage: estima tokens pela porcentagem; barra cheia.
	if got, want := r.render(), "ctx 100% ██████ 200k/200k"; got != want {
		t.Errorf("got %q, quer %q", got, want)
	}
	if got := r.ctxBar(150); got != "██████" {
		t.Errorf("porcentagem acima de 100 deve limitar a barra: %q", got)
	}
	if got := r.ctxBar(0); got != "░░░░░░" {
		t.Errorf("0%% deve ser barra vazia: %q", got)
	}
}

func TestFmtSize(t *testing.T) {
	cases := map[int64]string{1_000_000: "1M", 200_000: "200k", 1_500_000: "1.5M", 500: "500"}
	for n, want := range cases {
		if got := fmtSize(n); got != want {
			t.Errorf("fmtSize(%d) = %q, quer %q", n, got, want)
		}
	}
}

func TestCostRate(t *testing.T) {
	r := newRenderer(t, `{"cost":{"total_cost_usd":3,"total_duration_ms":5400000}}`,
		func(c *Config) { c.Segments = []string{"cost_rate"} })
	if got, want := r.render(), "$2.00/h"; got != want { // US$ 3 em 1h30
		t.Errorf("got %q, quer %q", got, want)
	}
	r = newRenderer(t, `{"cost":{"total_cost_usd":3,"total_duration_ms":30000}}`,
		func(c *Config) { c.Segments = []string{"cost_rate"} })
	if got := r.segCostRate(); got != "" {
		t.Errorf("antes de 1 minuto não deve aparecer: %q", got)
	}
	r = newRenderer(t, `{"cost":{"total_duration_ms":600000}}`, nil)
	if got := r.segCostRate(); got != "" {
		t.Errorf("sem custo não deve aparecer: %q", got)
	}
}

func TestTokensSegment(t *testing.T) {
	r := newRenderer(t, `{"context_window":{"total_input_tokens":1260000,"total_output_tokens":45300}}`,
		func(c *Config) { c.Segments = []string{"tokens"} })
	if got, want := r.render(), "↓ 1.3M ↑ 45.3k"; got != want {
		t.Errorf("got %q, quer %q", got, want)
	}
	r = newRenderer(t, `{"context_window":{"total_input_tokens":0}}`, nil)
	if got := r.segTokens(); got != "" {
		t.Errorf("zerado não deve aparecer: %q", got)
	}
}

func TestCacheExpiredIsBoldRed(t *testing.T) {
	raw := `{"context_window":{"current_usage":{"cache_read_input_tokens":1000}}}`
	r := newRenderer(t, raw, func(c *Config) { on := true; c.Color = &on; c.Segments = []string{"cache"} })
	r.cacheLast = t0.Add(-time.Hour)
	if got := r.render(); !strings.Contains(got, "\x1b[1;38;5;203m⚠ expirado") {
		t.Errorf("expirado deveria ser vermelho em negrito: %q", got)
	}
}

func TestGitAheadBehindSegment(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)
	os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("ref: refs/heads/main\n"), 0o644)
	raw := `{"workspace":{"current_dir":` + strconv.Quote(dir) + `}}`
	fake := func(st gitState) func(string) gitState { return func(string) gitState { return st } }

	r := newRenderer(t, raw, func(c *Config) { c.Segments = []string{"git"}; c.GitDirty = true })
	r.gitStat = fake(gitState{Dirty: true, HasUpstream: true, Ahead: 2, Behind: 1})
	if got, want := r.render(), "⎇ main* ↑2 ↓1"; got != want {
		t.Errorf("got %q, quer %q", got, want)
	}
	r.gitStat = fake(gitState{HasUpstream: true})
	if got, want := r.render(), "⎇ main"; got != want {
		t.Errorf("em dia com o remote: got %q, quer %q", got, want)
	}
	r.gitStat = fake(gitState{Ahead: 5}) // sem upstream: ignora ahead/behind
	if got, want := r.render(), "⎇ main"; got != want {
		t.Errorf("sem upstream: got %q, quer %q", got, want)
	}
	off := false
	r.cfg.GitAheadBehind = &off
	r.gitStat = fake(gitState{HasUpstream: true, Ahead: 3})
	if got, want := r.render(), "⎇ main"; got != want {
		t.Errorf("git_ahead_behind=false: got %q, quer %q", got, want)
	}
}

func TestParseGitStatus(t *testing.T) {
	out := "# branch.oid abc\n# branch.head main\n# branch.upstream origin/main\n# branch.ab +2 -1\n1 .M N... 100644 100644 100644 a b arquivo.go\n"
	st := parseGitStatus(out)
	if !st.Dirty || !st.HasUpstream || st.Ahead != 2 || st.Behind != 1 {
		t.Errorf("parse incorreto: %+v", st)
	}
	st = parseGitStatus("# branch.oid abc\n# branch.head main\n")
	if st.Dirty || st.HasUpstream {
		t.Errorf("repositório limpo sem upstream: %+v", st)
	}
}

// Teste com git de verdade: origem, clone, commit local (ahead) e arquivo alterado.
func TestGitStatusRealRepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git não instalado")
	}
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "init.defaultBranch=main", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git %v falhou (%v): %s", args, err, out)
		}
	}
	base := t.TempDir()
	origin, work := filepath.Join(base, "origin.git"), filepath.Join(base, "work")
	git(base, "init", "--bare", origin)
	git(base, "clone", origin, work)
	os.WriteFile(filepath.Join(work, "a.txt"), []byte("1"), 0o644)
	git(work, "add", "a.txt")
	git(work, "commit", "-m", "um")
	git(work, "push", "-u", "origin", "HEAD:main")
	git(work, "branch", "--set-upstream-to=origin/main")

	if st := gitStatus(work); !st.HasUpstream || st.Ahead != 0 || st.Behind != 0 || st.Dirty {
		t.Fatalf("estado inicial deveria estar limpo e em dia: %+v", st)
	}
	os.WriteFile(filepath.Join(work, "a.txt"), []byte("2"), 0o644)
	git(work, "commit", "-am", "dois")
	os.WriteFile(filepath.Join(work, "a.txt"), []byte("3"), 0o644)
	if st := gitStatus(work); st.Ahead != 1 || !st.Dirty {
		t.Errorf("esperava ahead=1 e dirty: %+v", st)
	}
}
