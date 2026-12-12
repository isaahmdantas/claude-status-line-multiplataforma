package main

import (
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/term"
)

// O Claude Code não informa a largura do terminal ao comando da status line,
// então ela é descoberta consultando o próprio terminal. Se nada funcionar,
// a largura é "desconhecida" (0) e a linha não é adaptada.

// widthInfo descreve a largura detectada e de onde ela veio.
type widthInfo struct {
	Cols     int    // 0 = desconhecida
	Source   string // origem, para diagnóstico
	Explicit bool   // definida pelo usuário (env/config): não aplica margem
}

func atoiPositive(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

// detectWidth tenta, em ordem: CLAUDE_STATUS_LINE_WIDTH, max_width da
// configuração, stderr/stdout/stdin se forem terminal, o terminal de controle
// (/dev/tty ou CONOUT$) e por fim a variável COLUMNS.
func detectWidth(cfg Config) widthInfo {
	if n := atoiPositive(os.Getenv("CLAUDE_STATUS_LINE_WIDTH")); n > 0 {
		return widthInfo{n, "variável CLAUDE_STATUS_LINE_WIDTH", true}
	}
	if cfg.MaxWidth > 0 {
		return widthInfo{cfg.MaxWidth, "configuração max_width", true}
	}
	for _, f := range []*os.File{os.Stderr, os.Stdout, os.Stdin} {
		if w := fileWidth(f); w > 0 {
			return widthInfo{Cols: w, Source: "terminal (" + f.Name() + ")"}
		}
	}
	if w := ttyWidth(); w > 0 {
		return widthInfo{Cols: w, Source: "terminal de controle"}
	}
	if n := atoiPositive(os.Getenv("COLUMNS")); n > 0 {
		return widthInfo{Cols: n, Source: "variável COLUMNS"}
	}
	return widthInfo{Source: "desconhecida"}
}

func fileWidth(f *os.File) int {
	if f == nil {
		return 0
	}
	fd := int(f.Fd())
	if !term.IsTerminal(fd) {
		return 0
	}
	if w, _, err := term.GetSize(fd); err == nil && w > 0 {
		return w
	}
	return 0
}

// ttyWidth abre o terminal de controle diretamente: funciona mesmo quando
// stdin/stdout estão redirecionados (como no caso da status line).
func ttyWidth() int {
	name := "/dev/tty"
	if runtime.GOOS == "windows" {
		name = "CONOUT$"
	}
	f, err := os.OpenFile(name, os.O_RDWR, 0)
	if err != nil {
		return 0
	}
	defer f.Close()
	return fileWidth(f)
}

// availableWidth devolve quantas colunas a linha pode ocupar (0 = sem limite).
func availableWidth(cfg Config, w widthInfo) int {
	if !cfg.responsive() || w.Cols <= 0 {
		return 0
	}
	avail := w.Cols
	if !w.Explicit {
		avail -= cfg.widthMargin()
	}
	if avail < 10 {
		avail = 10
	}
	return avail
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// visWidth é a largura visível (sem códigos de cor) em colunas.
func visWidth(s string) int {
	return utf8.RuneCountInString(ansiRe.ReplaceAllString(s, ""))
}

// truncateVisible corta a linha em `max` colunas visíveis (preservando os
// códigos de cor) e termina com "…".
func truncateVisible(s string, max int) string {
	if max <= 0 || visWidth(s) <= max {
		return s
	}
	var b strings.Builder
	count := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			if loc := ansiRe.FindStringIndex(s[i:]); loc != nil && loc[0] == 0 {
				b.WriteString(s[i : i+loc[1]])
				i += loc[1]
				continue
			}
		}
		if count >= max-1 {
			break
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		b.WriteRune(r)
		i += size
		count++
	}
	b.WriteString("\x1b[0m…")
	return b.String()
}

// dropOrder: do menos para o mais importante. O modelo nunca é descartado.
var dropOrder = []string{
	"version", "lines", "duration", "width", "tokens", "cost_rate",
	"seven_day", "five_hour", "cost", "cache", "git", "dir", "ctx",
}

// renderFit monta a linha adaptando-a a `avail` colunas:
//  1. reduz detalhes (tokens do ctx/cache, tempo de reset, barra);
//  2. descarta segmentos, dos menos aos mais importantes;
//  3. como último recurso, corta com "…".
func (r *renderer) renderFit(avail int) string {
	if avail <= 0 {
		return r.render()
	}
	for detail := 0; detail <= 2; detail++ {
		r.detail = detail
		if out := r.render(); visWidth(out) <= avail {
			return out
		}
	}
	for _, name := range dropOrder {
		if !wantsSegment(r.cfg, name) || r.hidden[name] {
			continue
		}
		if r.hidden == nil {
			r.hidden = map[string]bool{}
		}
		r.hidden[name] = true
		if out := r.render(); visWidth(out) <= avail {
			return out
		}
	}
	return truncateVisible(r.render(), avail)
}

// segWidth é um segmento de diagnóstico: mostra a largura detectada.
func (r *renderer) segWidth() string {
	if r.width.Cols <= 0 {
		return r.paint(cGray, "↔ ?")
	}
	return r.paint(cGray, fmt.Sprintf("↔ %d", r.width.Cols))
}
