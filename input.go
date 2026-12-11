package main

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// Input é o JSON que o Claude Code envia para o comando da status line via stdin.
// Todos os campos são opcionais: versões diferentes do Claude Code enviam
// conjuntos diferentes, então ponteiros distinguem "ausente" de "zero".
type Input struct {
	SessionID string `json:"session_id"`
	Cwd       string `json:"cwd"`
	Version   string `json:"version"`
	Model     struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	} `json:"model"`
	Workspace struct {
		CurrentDir string `json:"current_dir"`
	} `json:"workspace"`
	ContextWindow struct {
		TotalInputTokens  *int64   `json:"total_input_tokens"`
		TotalOutputTokens *int64   `json:"total_output_tokens"`
		ContextWindowSize *int64   `json:"context_window_size"`
		UsedPercentage    *float64 `json:"used_percentage"`
		CurrentUsage      *struct {
			InputTokens              int64 `json:"input_tokens"`
			OutputTokens             int64 `json:"output_tokens"`
			CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
			CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
		} `json:"current_usage"`
	} `json:"context_window"`
	RateLimits struct {
		FiveHour *RateWindow `json:"five_hour"`
		SevenDay *RateWindow `json:"seven_day"`
	} `json:"rate_limits"`
	Cost struct {
		TotalCostUSD      *float64 `json:"total_cost_usd"`
		TotalDurationMS   *int64   `json:"total_duration_ms"`
		TotalLinesAdded   *int64   `json:"total_lines_added"`
		TotalLinesRemoved *int64   `json:"total_lines_removed"`
	} `json:"cost"`
}

// RateWindow é uma janela de limite de uso (5 horas ou 7 dias).
type RateWindow struct {
	UsedPercentage *float64 `json:"used_percentage"`
	ResetsAt       FlexTime `json:"resets_at"`
}

// FlexTime aceita o instante de reset como segundos Unix, milissegundos Unix
// (número ou string) ou texto RFC 3339. Valor ausente/ilegível vira zero.
type FlexTime struct{ time.Time }

func (f *FlexTime) UnmarshalJSON(b []byte) error {
	s := strings.Trim(strings.TrimSpace(string(b)), `"`)
	if s == "" || s == "null" {
		return nil
	}
	if n, err := strconv.ParseFloat(s, 64); err == nil {
		if n > 1e12 { // milissegundos
			f.Time = time.UnixMilli(int64(n))
		} else {
			f.Time = time.Unix(int64(n), 0)
		}
		return nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		f.Time = t
	}
	return nil
}

// parseInput decodifica o JSON de entrada. Em caso de erro devolve um Input
// vazio: a status line nunca deve quebrar a sessão por causa de entrada ruim.
func parseInput(raw []byte) (Input, error) {
	var in Input
	raw = bytes.TrimPrefix(raw, []byte("\xef\xbb\xbf")) // BOM (PowerShell)
	if len(bytes.TrimSpace(raw)) == 0 {
		return in, nil
	}
	err := json.Unmarshal(raw, &in)
	return in, err
}
