package chat

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecuteToolReadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(path, []byte("isi catatan"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := executeTool("read_file", `{"path":"`+path+`"}`)
	if err != nil {
		t.Fatalf("executeTool: %v", err)
	}
	if !strings.Contains(out, "isi catatan") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestExecuteToolUnknown(t *testing.T) {
	if _, err := executeTool("nope", `{}`); err == nil {
		t.Fatal("expected error for unknown tool")
	}
}

func TestExecuteToolBadArgs(t *testing.T) {
	if _, err := executeTool("read_file", `{bukan json`); err == nil {
		t.Fatal("expected error for invalid arguments")
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("abcdef", 3); got != "abc\n...[dipotong]" {
		t.Fatalf("got %q", got)
	}
}

func TestSystemPromptCustom(t *testing.T) {
	o := &Orchestrator{cfg: &Config{SystemPrompt: "prompt kustom"}}
	if got := o.systemPrompt(); got != "prompt kustom" {
		t.Fatalf("systemPrompt = %q", got)
	}
	o2 := &Orchestrator{}
	if got := o2.systemPrompt(); got != DefaultSystemPrompt() {
		t.Fatal("systemPrompt bawaan tidak cocok")
	}
}

func TestToolDefinitions(t *testing.T) {
	defs := toolDefinitions()
	if len(defs) != 5 {
		t.Fatalf("expected 5 tools, got %d", len(defs))
	}
	names := map[string]bool{}
	for _, d := range defs {
		names[d.Function.Name] = true
	}
	for _, want := range []string{"read_file", "write_file", "list_files", "run_command", "fetch_url"} {
		if !names[want] {
			t.Errorf("missing tool definition: %s", want)
		}
	}
}
