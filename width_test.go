package main

import (
	"strings"
	"testing"
)

const fullInput = `{
  "session_id":"s","version":"2.1.0",
  "model":{"id":"claude-opus-5-5","display_name":"Opus 5.5"},
  "workspace":{"current_dir":"/tmp/meu-projeto-com-nome-comprido"},
  "context_window":{"used_percentage":42,"context_window_size":200000,"total_input_tokens":182000,"total_output_tokens":41500,
    "current_usage":{"input_tokens":41000,"cache_read_input_tokens":41200,"cache_creation_input_tokens":1300}},
  "rate_limits":{"five_hour":{"used_percentage":23,"resets_at":1800007800},"seven_day":{"used_percentage":61,"resets_at":1800259200}},
  "cost":{"total_cost_usd":1.23,"total_duration_ms":1800000}
}`

func fitRenderer(t *testing.T, color bool) *renderer {
	t.Helper()
	r := newRenderer(t, fullInput, func(c *Config) {
		c.Color = &color
		c.Segments = []string{"dir", "model", "ctx", "cache", "five_hour", "seven_day", "cost", "cost_rate", "tokens"}
	})
	r.cacheLast = t0
	return r
}

func TestVisWidthAndTruncate(t *testing.T) {
	colored := "\x1b[38;5;80mabcdef\x1b[0m │ gh"
	if got := visWidth(colored); got != 11 {
		t.Errorf("visWidth = %d, quer 11", got)
	}
	cut := truncateVisible(colored, 5)
	if got := visWidth(cut); got != 5 || !strings.HasSuffix(cut, "…") {
		t.Errorf("truncate: largura %d, %q", got, cut)
	}
	if got := truncateVisible("curta", 20); got != "curta" {
		t.Errorf("não deve cortar o que cabe: %q", got)
	}
}

func TestRenderFitFullWhenWide(t *testing.T) {
	r := fitRenderer(t, false)
	full := r.render()
	r = fitRenderer(t, false)
	if got := r.renderFit(visWidth(full)); got != full {
		t.Errorf("com espaço suficiente a linha deve ficar completa:\n%q\n%q", got, full)
	}
	if got := r.renderFit(0); got != full {
		t.Errorf("sem limite deve ficar completa: %q", got)
	}
}

// Em qualquer largura (a partir de 10) a linha nunca passa do limite.
func TestRenderFitNeverExceeds(t *testing.T) {
	for _, color := range []bool{false, true} {
		for avail := 10; avail <= 200; avail++ {
			r := fitRenderer(t, color)
			out := r.renderFit(avail)
			if w := visWidth(out); w > avail {
				t.Fatalf("color=%v avail=%d: largura %d excede: %q", color, avail, w, out)
			}
			if strings.Contains(out, "\n") {
				t.Fatalf("avail=%d: não pode quebrar linha: %q", avail, out)
			}
		}
	}
}

func TestRenderFitKeepsImportantAndOrder(t *testing.T) {
	r := fitRenderer(t, false)
	out := r.renderFit(60)
	for _, want := range []string{"Opus 5.5", "ctx 42%"} {
		if !strings.Contains(out, want) {
			t.Errorf("faltou %q em %q", want, out)
		}
	}
	for _, dropped := range []string{"↓", "/h"} { // menos importantes saem primeiro
		if strings.Contains(out, dropped) {
			t.Errorf("%q deveria ter sido descartado em %q", dropped, out)
		}
	}
	// A ordem dos segmentos restantes é preservada.
	if strings.Index(out, "Opus") > strings.Index(out, "ctx") {
		t.Errorf("ordem alterada: %q", out)
	}
}

func TestRenderFitReducesDetailsBeforeDropping(t *testing.T) {
	r := fitRenderer(t, false)
	full := visWidth(r.render())
	r = fitRenderer(t, false)
	out := r.renderFit(full - 10) // pouco menos: só reduz detalhes
	if !strings.Contains(out, "$2.46/h") || !strings.Contains(out, "↓") {
		t.Errorf("não deveria descartar segmentos por tão pouco: %q", out)
	}
	if strings.Contains(out, "83.5k/200k") {
		t.Errorf("deveria ter reduzido os detalhes do ctx: %q", out)
	}
}

func TestDetectWidthOverrides(t *testing.T) {
	t.Setenv("CLAUDE_STATUS_LINE_WIDTH", "77")
	if w := detectWidth(Config{MaxWidth: 99}); w.Cols != 77 || !w.Explicit {
		t.Errorf("env deveria vencer: %+v", w)
	}
	t.Setenv("CLAUDE_STATUS_LINE_WIDTH", "")
	if w := detectWidth(Config{MaxWidth: 99}); w.Cols != 99 || !w.Explicit {
		t.Errorf("max_width: %+v", w)
	}
	t.Setenv("CLAUDE_STATUS_LINE_WIDTH", "abc")
	if w := detectWidth(Config{MaxWidth: 55}); w.Cols != 55 {
		t.Errorf("valor inválido deve ser ignorado: %+v", w)
	}
}

func TestAvailableWidth(t *testing.T) {
	cfg := defaultConfig()
	if got := availableWidth(cfg, widthInfo{Cols: 100}); got != 94 { // margem padrão 6
		t.Errorf("auto: %d", got)
	}
	if got := availableWidth(cfg, widthInfo{Cols: 100, Explicit: true}); got != 100 {
		t.Errorf("explícita não tem margem: %d", got)
	}
	if got := availableWidth(cfg, widthInfo{}); got != 0 {
		t.Errorf("desconhecida = sem limite: %d", got)
	}
	m := 0
	cfg.WidthMargin = &m
	if got := availableWidth(cfg, widthInfo{Cols: 100}); got != 100 {
		t.Errorf("margem 0: %d", got)
	}
	off := false
	cfg.Responsive = &off
	if got := availableWidth(cfg, widthInfo{Cols: 50, Explicit: true}); got != 0 {
		t.Errorf("responsive=false desliga: %d", got)
	}
	if got := availableWidth(defaultConfig(), widthInfo{Cols: 12}); got != 10 {
		t.Errorf("mínimo de 10 colunas: %d", got)
	}
}

func TestRunRespectsWidthEnv(t *testing.T) {
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	t.Setenv("NO_COLOR", "1")
	t.Setenv("CLAUDE_STATUS_LINE_WIDTH", "70")
	if out := run([]byte(fullInput), false); visWidth(out) > 70 {
		t.Errorf("run excedeu 70 colunas (%d): %q", visWidth(out), out)
	}
	t.Setenv("CLAUDE_STATUS_LINE_WIDTH", "400")
	if out := run([]byte(fullInput), false); visWidth(out) < 100 {
		t.Errorf("com 400 colunas deveria mostrar tudo: %q", out)
	}
}

func TestWidthSegment(t *testing.T) {
	r := newRenderer(t, `{}`, func(c *Config) { c.Segments = []string{"width"} })
	r.width = widthInfo{Cols: 120}
	if got, want := r.render(), "↔ 120"; got != want {
		t.Errorf("got %q, quer %q", got, want)
	}
	r.width = widthInfo{}
	if got, want := r.render(), "↔ ?"; got != want {
		t.Errorf("got %q, quer %q", got, want)
	}
}
