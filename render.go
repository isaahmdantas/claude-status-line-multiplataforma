package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type labels struct {
	ctx, cache, expires, expired, resets string
}

var i18n = map[string]labels{
	"en": {ctx: "ctx", cache: "cache", expires: "expires", expired: "expired", resets: "resets"},
	"pt": {ctx: "ctx", cache: "cache", expires: "expira", expired: "expirado", resets: "reseta"},
}

// renderer reúne tudo o que é preciso para montar a linha. `now` é injetado
// para tornar a saída determinística nos testes.
type renderer struct {
	in    Input
	cfg   Config
	now   time.Time
	lbl   labels
	color bool
	// detail: 0 = completo, 1 = sem detalhes secundários, 2 = mínimo (modo responsivo).
	detail int
	// hidden: segmentos descartados pelo modo responsivo.
	hidden map[string]bool
	// width é a largura detectada (usada pelo segmento "width").
	width widthInfo
	// gitStat permite trocar a consulta ao git nos testes (nil = git real).
	gitStat func(dir string) gitState
	// cacheLast é o instante da última atividade do cache (zero = desconhecido).
	cacheLast time.Time
}

// Paleta ANSI 256.
const (
	cGreen  = 114
	cYellow = 221
	cRed    = 203
	cBlue   = 75
	cPurple = 171
	cCyan   = 80
	cGray   = 245
	cWhite  = 252
)

func (r *renderer) paint(code int, s string) string {
	if !r.color || s == "" {
		return s
	}
	return fmt.Sprintf("\x1b[38;5;%dm%s\x1b[0m", code, s)
}

func (r *renderer) paintBold(code int, s string) string {
	if !r.color || s == "" {
		return s
	}
	return fmt.Sprintf("\x1b[1;38;5;%dm%s\x1b[0m", code, s)
}

// pctColor: verde até 50%, amarelo até 80%, vermelho acima.
func pctColor(p float64) int {
	switch {
	case p < 50:
		return cGreen
	case p < 80:
		return cYellow
	default:
		return cRed
	}
}

func (r *renderer) render() string {
	var parts []string
	for _, name := range r.cfg.Segments {
		name = strings.TrimSpace(name)
		if r.hidden[name] {
			continue
		}
		if s := r.segment(name); s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return "claude"
	}
	return strings.Join(parts, r.paint(cGray, r.cfg.Separator))
}

func (r *renderer) segment(name string) string {
	switch name {
	case "dir":
		return r.segDir()
	case "git":
		return r.segGit()
	case "model":
		return r.segModel()
	case "ctx":
		return r.segCtx()
	case "cache":
		return r.segCache()
	case "five_hour":
		return r.segRate("5h", r.in.RateLimits.FiveHour)
	case "seven_day":
		return r.segRate("7d", r.in.RateLimits.SevenDay)
	case "cost":
		if c := r.in.Cost.TotalCostUSD; c != nil {
			return r.paint(cWhite, fmt.Sprintf("$%.2f", *c))
		}
	case "width":
		return r.segWidth()
	case "cost_rate":
		return r.segCostRate()
	case "tokens":
		return r.segTokens()
	case "duration":
		if d := r.in.Cost.TotalDurationMS; d != nil && *d > 0 {
			return r.paint(cGray, fmtDuration(time.Duration(*d)*time.Millisecond))
		}
	case "lines":
		a, d := r.in.Cost.TotalLinesAdded, r.in.Cost.TotalLinesRemoved
		if a != nil || d != nil {
			return r.paint(cGreen, fmt.Sprintf("+%d", deref(a))) + " " + r.paint(cRed, fmt.Sprintf("-%d", deref(d)))
		}
	case "version":
		if r.in.Version != "" {
			return r.paint(cGray, "v"+strings.TrimPrefix(r.in.Version, "v"))
		}
	}
	return ""
}

func (r *renderer) workDir() string {
	if r.in.Workspace.CurrentDir != "" {
		return r.in.Workspace.CurrentDir
	}
	return r.in.Cwd
}

func (r *renderer) segDir() string {
	dir := r.workDir()
	if dir == "" {
		return ""
	}
	dir = filepath.Clean(filepath.FromSlash(dir))
	if r.cfg.DirStyle == "full" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if rest, ok := strings.CutPrefix(dir, home); ok && (rest == "" || rest[0] == filepath.Separator) {
				dir = "~" + rest
			}
		}
		return r.paint(cCyan, dir)
	}
	base := filepath.Base(dir)
	if base == "." || base == string(filepath.Separator) || base == "" {
		base = dir
	}
	return r.paint(cCyan, base)
}

func (r *renderer) segGit() string {
	dir := r.workDir()
	br := gitBranch(dir)
	if br == "" {
		return ""
	}
	var st gitState
	if r.cfg.GitDirty || r.cfg.aheadBehind() {
		stat := r.gitStat
		if stat == nil {
			stat = gitStatus
		}
		st = stat(dir)
	}
	if r.cfg.GitDirty && st.Dirty {
		br += "*"
	}
	out := r.paint(cPurple, "⎇ "+br)
	if r.cfg.aheadBehind() && st.HasUpstream {
		if st.Ahead > 0 {
			out += " " + r.paint(cGreen, fmt.Sprintf("↑%d", st.Ahead))
		}
		if st.Behind > 0 {
			out += " " + r.paint(cYellow, fmt.Sprintf("↓%d", st.Behind))
		}
	}
	return out
}

// segCostRate estima o custo por hora com base na duração total da sessão
// (relógio, incluindo pausas). Só aparece após 1 minuto, para não oscilar.
func (r *renderer) segCostRate() string {
	c, d := r.in.Cost.TotalCostUSD, r.in.Cost.TotalDurationMS
	if c == nil || d == nil || *d < 60_000 {
		return ""
	}
	perHour := *c / (float64(*d) / 3_600_000)
	return r.paint(cWhite, fmt.Sprintf("$%.2f/h", perHour))
}

// segTokens mostra o total de tokens de entrada (↓) e saída (↑) da sessão.
func (r *renderer) segTokens() string {
	in, out := r.in.ContextWindow.TotalInputTokens, r.in.ContextWindow.TotalOutputTokens
	if deref(in) == 0 && deref(out) == 0 {
		return ""
	}
	return r.paint(cGray, "↓ ") + r.paint(cWhite, fmtTokens(deref(in))) + " " +
		r.paint(cGray, "↑ ") + r.paint(cWhite, fmtTokens(deref(out)))
}

func (r *renderer) segModel() string {
	name := r.in.Model.DisplayName
	if name == "" {
		name = r.in.Model.ID
	}
	if name == "" {
		return ""
	}
	id := strings.ToLower(r.in.Model.ID + " " + name)
	code := cWhite
	switch {
	case strings.Contains(id, "opus"):
		code = cPurple
	case strings.Contains(id, "sonnet"):
		code = cBlue
	case strings.Contains(id, "haiku"):
		code = cGreen
	}
	return r.paint(code, name)
}

const ctxBarWidth = 6

func (r *renderer) segCtx() string {
	p := r.in.ContextWindow.UsedPercentage
	if p == nil {
		return ""
	}
	out := r.paint(cGray, r.lbl.ctx+" ") + r.paint(pctColor(*p), fmt.Sprintf("%.0f%%", *p))
	if r.cfg.CtxStyle == "compact" || r.detail >= 2 {
		return out
	}
	out += " " + r.ctxBar(*p)
	size := deref(r.in.ContextWindow.ContextWindowSize)
	if size > 0 && r.detail == 0 {
		out += " " + r.paint(cGray, fmtTokens(r.ctxUsedTokens(*p, size))+"/"+fmtSize(size))
	}
	return out
}

// ctxBar desenha a barra de progresso do contexto (ex.: "█░░░░░").
func (r *renderer) ctxBar(pct float64) string {
	filled := int(math.Round(pct / 100 * ctxBarWidth))
	if filled < 0 {
		filled = 0
	}
	if filled > ctxBarWidth {
		filled = ctxBarWidth
	}
	return r.paint(pctColor(pct), strings.Repeat("█", filled)) +
		r.paint(cGray, strings.Repeat("░", ctxBarWidth-filled))
}

// ctxUsedTokens: tokens ocupando o contexto na última chamada (entrada +
// cache). Sem esse dado, estima a partir da porcentagem.
func (r *renderer) ctxUsedTokens(pct float64, size int64) int64 {
	if u := r.in.ContextWindow.CurrentUsage; u != nil {
		if n := u.InputTokens + u.CacheReadInputTokens + u.CacheCreationInputTokens; n > 0 {
			return n
		}
	}
	return int64(pct / 100 * float64(size))
}

// cacheTokens soma leitura + criação de cache da última chamada à API.
func (r *renderer) cacheTokens() int64 {
	u := r.in.ContextWindow.CurrentUsage
	if u == nil {
		return 0
	}
	return u.CacheReadInputTokens + u.CacheCreationInputTokens
}

func (r *renderer) segCache() string {
	tokens := r.cacheTokens()
	if tokens <= 0 || r.cacheLast.IsZero() {
		return ""
	}
	out := r.paint(cGray, r.lbl.cache+" ")
	if r.detail == 0 {
		out += r.paint(cWhite, fmtTokens(tokens)) + " "
	}
	remaining := time.Duration(r.cfg.CacheTTLSeconds)*time.Second - r.now.Sub(r.cacheLast)
	if remaining <= 0 {
		return out + r.paintBold(cRed, "⚠ "+r.lbl.expired)
	}
	code := cGreen
	if remaining < 60*time.Second {
		code = cYellow
	}
	return out + r.paint(cGray, r.lbl.expires+" ") + r.paint(code, fmtDuration(remaining))
}

func (r *renderer) segRate(tag string, w *RateWindow) string {
	if w == nil || w.UsedPercentage == nil {
		return ""
	}
	out := r.paint(cGray, tag+" ") + r.paint(pctColor(*w.UsedPercentage), fmt.Sprintf("%.0f%%", *w.UsedPercentage))
	if !w.ResetsAt.IsZero() && r.detail == 0 {
		if d := w.ResetsAt.Sub(r.now); d > 0 {
			out += r.paint(cGray, " "+r.lbl.resets+" "+fmtDuration(d))
		}
	}
	return out
}

func deref(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

// fmtTokens: 950 → "950", 12345 → "12.3k", 1_250_000 → "1.2M".
func fmtTokens(n int64) string {
	switch {
	case n >= 1_000_000:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1_000_000), ".0") + "M"
	case n >= 1_000:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1_000), ".0") + "k"
	default:
		return fmt.Sprintf("%d", n)
	}
}

// fmtSize formata o tamanho da janela sem casas inúteis: 200000 → "200k", 1000000 → "1M".
func fmtSize(n int64) string {
	switch {
	case n >= 1_000_000:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1_000_000), ".0") + "M"
	case n >= 1_000:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1_000), ".0") + "k"
	default:
		return fmt.Sprintf("%d", n)
	}
}

// fmtDuration: "42s", "3m12s", "2h05m", "3d4h".
func fmtDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int64(d.Round(time.Second) / time.Second)
	switch {
	case s >= 86400:
		return fmt.Sprintf("%dd%dh", s/86400, s%86400/3600)
	case s >= 3600:
		return fmt.Sprintf("%dh%02dm", s/3600, s%3600/60)
	case s >= 60:
		return fmt.Sprintf("%dm%02ds", s/60, s%60)
	default:
		return fmt.Sprintf("%ds", s)
	}
}
