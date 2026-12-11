package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// O prompt cache da Anthropic expira se ficar sem uso pelo TTL (5 min por
// padrão). O Claude Code não informa isso diretamente, então inferimos:
// cada vez que a quantidade de tokens em cache muda, houve uma nova chamada
// à API e o relógio reinicia.

type cacheEntry struct {
	CacheTokens  int64 `json:"cache_tokens"`
	LastSeenUnix int64 `json:"last_seen_unix"`
}

type cacheState map[string]cacheEntry

const stateRetention = 24 * time.Hour

func statePath() string {
	return filepath.Join(claudeDir(), "claude-status-line-cache-state.json")
}

func loadState() cacheState {
	st := cacheState{}
	if b, err := os.ReadFile(statePath()); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	if st == nil {
		st = cacheState{}
	}
	return st
}

// saveState grava de forma atômica (arquivo temporário + rename) para que
// várias sessões simultâneas não corrompam o arquivo. Falhas são ignoradas.
func saveState(st cacheState) {
	b, err := json.Marshal(st)
	if err != nil {
		return
	}
	path := statePath()
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cache-state-*")
	if err != nil {
		return
	}
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if werr != nil || cerr != nil || os.Rename(tmp.Name(), path) != nil {
		_ = os.Remove(tmp.Name())
	}
}

// touchCache atualiza o estado da sessão e informa se algo mudou (precisa
// gravar). Devolve o instante da última atividade do cache.
func touchCache(st cacheState, session string, tokens int64, now time.Time) (last time.Time, changed bool) {
	if session == "" {
		session = "default"
	}
	e, ok := st[session]
	if !ok || e.CacheTokens != tokens {
		st[session] = cacheEntry{CacheTokens: tokens, LastSeenUnix: now.Unix()}
		changed = true
		e = st[session]
	}
	// Limpeza de sessões antigas.
	for k, v := range st {
		if now.Sub(time.Unix(v.LastSeenUnix, 0)) > stateRetention {
			delete(st, k)
			changed = true
		}
	}
	return time.Unix(e.LastSeenUnix, 0), changed
}
