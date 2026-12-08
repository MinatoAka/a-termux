package chat

import (
	"fmt"
	"strings"

	"a-termux/internal/llama"
	"a-termux/internal/model"
)

const systemPrompt = `Kamu adalah asisten AI offline yang berjalan di Termux/Android.
Jawab dengan bahasa Indonesia yang jelas dan ringkas.
Kamu punya akses ke beberapa tool (read_file, write_file, list_files, run_command, fetch_url).
Gunakan tool bila memang dibutuhkan untuk menjawab, lalu jelaskan hasilnya kepada pengguna.
Jangan mengarang isi file atau hasil perintah; panggil tool untuk memastikannya.`

const maxToolRounds = 5

// Orchestrator menjalankan percakapan model + eksekusi tool.
type Orchestrator struct {
	cfg       *Config
	modelPath string
	server    *llama.Server
}

// NewOrchestrator memuat config aktif dan memakai server llama yang sudah jalan.
func NewOrchestrator(server *llama.Server) *Orchestrator {
	cfg, err := loadConfig()
	if err != nil {
		return &Orchestrator{server: server}
	}
	return &Orchestrator{cfg: cfg, modelPath: model.ResolveModelPath(cfg.ActiveModel), server: server}
}

// DefaultSystemPrompt mengembalikan prompt sistem bawaan.
func DefaultSystemPrompt() string { return systemPrompt }

// systemPrompt mengembalikan prompt sistem kustom dari config bila ada,
// kalau tidak memakai prompt bawaan.
func (o *Orchestrator) systemPrompt() string {
	if o.cfg != nil && strings.TrimSpace(o.cfg.SystemPrompt) != "" {
		return o.cfg.SystemPrompt
	}
	return systemPrompt
}

// Run mengirim input pengguna, menjalankan tool bila diminta model, dan
// mengembalikan jawaban akhir.
func (o *Orchestrator) Run(input string) (string, error) {
	if o.modelPath == "" {
		return "", fmt.Errorf("belum ada model aktif; download model dulu")
	}
	if o.server == nil {
		return "", fmt.Errorf("model belum dimuat; restart setelah model aktif")
	}

	messages := []llama.Message{
		{Role: "system", Content: o.systemPrompt()},
		{Role: "user", Content: input},
	}

	var lastToolResult string
	for round := 0; round < maxToolRounds; round++ {
		msg, err := o.server.Chat(messages, toolDefinitions())
		if err != nil {
			if lastToolResult != "" {
				return lastToolResult, nil
			}
			return "", err
		}

		if len(msg.ToolCalls) == 0 {
			answer := strings.TrimSpace(msg.Content)
			if answer == "" && lastToolResult != "" {
				return lastToolResult, nil
			}
			return answer, nil
		}

		// Simpan pesan asisten (berisi tool_calls) agar riwayat konsisten.
		messages = append(messages, llama.Message{
			Role:      "assistant",
			Content:   msg.Content,
			ToolCalls: msg.ToolCalls,
		})

		for _, tc := range msg.ToolCalls {
			result, err := executeTool(tc.Function.Name, tc.Function.Arguments)
			if err != nil {
				result = "error: " + err.Error()
			}
			lastToolResult = result
			messages = append(messages, llama.Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Content:    truncate(result, 6000),
			})
		}
	}

	if lastToolResult != "" {
		return lastToolResult, nil
	}
	return "", fmt.Errorf("tool loop melebihi %d putaran", maxToolRounds)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "\n...[dipotong]"
}
