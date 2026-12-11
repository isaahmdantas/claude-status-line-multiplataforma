package main

import (
	"context"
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

// gitDirty informa se há alterações não commitadas. Usa o git com limite de
// tempo; em qualquer falha (sem git, timeout) devolve false.
func gitDirty(dir string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "status", "--porcelain", "-uno")
	out, err := cmd.Output()
	return err == nil && len(strings.TrimSpace(string(out))) > 0
}
