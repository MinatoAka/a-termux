package chat

import (
	"context"
	"encoding/json"
	"fmt"

	"a-termux/internal/llama"
	"a-termux/internal/tools"
	"github.com/MinatoAka/myhttp/ai"
)

// toolDefinitions mengembalikan skema 5 tool yang bisa dipanggil model.
func toolDefinitions() []llama.Tool {
	return []llama.Tool{
		{
			Type: "function",
			Function: llama.FunctionDef{
				Name:        "read_file",
				Description: "Baca isi file teks dari disk.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path": map[string]interface{}{
							"type":        "string",
							"description": "Path file yang akan dibaca.",
						},
					},
					"required": []string{"path"},
				},
			},
		},
		{
			Type: "function",
			Function: llama.FunctionDef{
				Name:        "write_file",
				Description: "Tulis konten teks ke sebuah file (menimpa isi lama).",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"path": map[string]interface{}{
							"type":        "string",
							"description": "Path file tujuan.",
						},
						"content": map[string]interface{}{
							"type":        "string",
							"description": "Konten yang akan ditulis.",
						},
					},
					"required": []string{"path", "content"},
				},
			},
		},
		{
			Type: "function",
			Function: llama.FunctionDef{
				Name:        "list_files",
				Description: "Daftar file di dalam sebuah direktori secara rekursif.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"dir": map[string]interface{}{
							"type":        "string",
							"description": "Path direktori.",
						},
					},
					"required": []string{"dir"},
				},
			},
		},
		{
			Type: "function",
			Function: llama.FunctionDef{
				Name:        "run_command",
				Description: "Jalankan perintah shell lokal dan kembalikan output-nya.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"cmd": map[string]interface{}{
							"type":        "string",
							"description": "Perintah shell yang akan dijalankan.",
						},
					},
					"required": []string{"cmd"},
				},
			},
		},
		{
			Type: "function",
			Function: llama.FunctionDef{
				Name:        "fetch_url",
				Description: "Ambil isi halaman web (http/https) dan kembalikan teksnya.",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"url": map[string]interface{}{
							"type":        "string",
							"description": "URL http/https yang akan diambil.",
						},
					},
					"required": []string{"url"},
				},
			},
		},
	}
}

// executeTool menjalankan tool berdasarkan nama dan argumen JSON.
func executeTool(name, arguments string) (string, error) {
	var args map[string]interface{}
	if arguments != "" {
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return "", fmt.Errorf("argumen tool tidak valid: %w", err)
		}
	}

	str := func(key string) string {
		if v, ok := args[key].(string); ok {
			return v
		}
		return ""
	}

	switch name {
	case "read_file":
		return tools.ReadFile(str("path"))
	case "write_file":
		if err := tools.WriteFile(str("path"), str("content")); err != nil {
			return "", err
		}
		return fmt.Sprintf("File %s berhasil ditulis.", str("path")), nil
	case "list_files":
		return tools.ListFiles(str("dir"))
	case "run_command":
		return tools.RunCommand(str("cmd"))
	case "fetch_url":
		p := ai.Policy{}
		tf := ai.NewFetchTool(nil, p)
		argsJSON, _ := json.Marshal(map[string]string{"url": str("url")})
		result, err := tf.Call(context.Background(), argsJSON)
		if err != nil {
			return "", err
		}
		return result, nil
	default:
		return "", fmt.Errorf("tool tidak dikenal: %s", name)
	}
}
