package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// gitBranch descobre a branch lendo .git/HEAD diretamente (sem executar o
// git, então é rápido). Suporta worktrees e submódulos (.git como arquivo).
// Em HEAD destacado devolve o hash curto. Sem repositório devolve "".
func gitBranch(dir string) string {
	gitDir := findGitDir(dir)
	if gitDir == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return ""
	}
	head := strings.TrimSpace(string(b))
	if ref, ok := strings.CutPrefix(head, "ref: refs/heads/"); ok {
		return ref
	}
	if ref, ok := strings.CutPrefix(head, "ref: "); ok {
		return ref
	}
	if len(head) >= 7 {
		return head[:7]
	}
	return head
}

func findGitDir(dir string) string {
	if dir == "" {
		return ""
	}
	dir, _ = filepath.Abs(dir)
	for {
		p := filepath.Join(dir, ".git")
		if fi, err := os.Stat(p); err == nil {
			if fi.IsDir() {
				return p
			}
			// Worktree/submódulo: arquivo com "gitdir: <caminho>".
			if b, err := os.ReadFile(p); err == nil {
				if rel, ok := strings.CutPrefix(strings.TrimSpace(string(b)), "gitdir: "); ok {
					if !filepath.IsAbs(rel) {
						rel = filepath.Join(dir, rel)
					}
					return filepath.Clean(rel)
				}
			}
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// gitState resume o estado do repositório em relação ao remote.
type gitState struct {
	Dirty       bool // há alterações em arquivos rastreados
	HasUpstream bool // a branch tem upstream configurado
	Ahead       int  // commits locais ainda não enviados
	Behind      int  // commits do remote ainda não baixados
}

// gitStatus executa UM `git status` (com limite de tempo) e extrai alterações
// e ahead/behind. Em qualquer falha (sem git, timeout) devolve o estado vazio.
func gitStatus(dir string) gitState {
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "status", "--porcelain=v2", "--branch", "-uno")
	out, err := cmd.Output()
	if err != nil {
		return gitState{}
	}
	return parseGitStatus(string(out))
}

// parseGitStatus interpreta a saída de `git status --porcelain=v2 --branch`.
func parseGitStatus(out string) gitState {
	var st gitState
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		switch {
		case line == "":
		case strings.HasPrefix(line, "# branch.ab "):
			var a, b int
			if _, err := fmt.Sscanf(strings.TrimPrefix(line, "# branch.ab "), "+%d -%d", &a, &b); err == nil {
				st.HasUpstream, st.Ahead, st.Behind = true, a, b
			}
		case strings.HasPrefix(line, "#"):
		default:
			st.Dirty = true
		}
	}
	return st
}
