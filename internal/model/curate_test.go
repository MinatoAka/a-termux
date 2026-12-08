package model

import "testing"

func TestFindGGUFPath(t *testing.T) {
	entries := []FileEntry{
		{Path: "README.md"},
		{Path: "model-Q8_0.gguf"},
		{Path: "model-Q4_K_M.gguf"},
	}
	if got := findGGUFPath(entries); got != "model-Q4_K_M.gguf" {
		t.Fatalf("got %q", got)
	}
}

func TestFileSize(t *testing.T) {
	entries := []FileEntry{
		{Path: "model-q4_k_m.gguf", Size: 123},
	}
	if got := fileSize(entries, "model-q4_k_m.gguf"); got != 123 {
		t.Fatalf("got %d", got)
	}
}

func TestRamRequirement(t *testing.T) {
	if got := RamRequirementGB(1_000_000_000); got < 1.19 || got > 1.21 {
		t.Fatalf("got %f", got)
	}
	if !FitsRAM(1_000_000_000, 2.0) {
		t.Fatal("1GB model should fit in 2GB RAM")
	}
	if FitsRAM(3_000_000_000, 2.0) {
		t.Fatal("3GB model should not fit in 2GB RAM")
	}
}

func TestParamSizeB(t *testing.T) {
	cases := map[string]float64{
		"Qwen/Qwen2.5-0.5B-Instruct-GGUF":         0.5,
		"Qwen/Qwen2.5-1.5B-Instruct-GGUF":         1.5,
		"bartowski/Llama-3.2-3B-Instruct-GGUF":    3,
		"unsloth/Qwen4-35B-A3B-GGUF":              35,
		"mradermacher/Hermes-3-Llama-3.2-3B-GGUF": 3,
	}
	for id, want := range cases {
		got, ok := paramSizeB(id)
		if !ok || got != want {
			t.Errorf("paramSizeB(%q) = %v,%v; mau %v,true", id, got, ok, want)
		}
	}
	if _, ok := paramSizeB("model-tanpa-ukuran"); ok {
		t.Error("expected no size for name without param count")
	}
}

func TestIsToolCapableInstruct(t *testing.T) {
	yes := []string{
		"Qwen/Qwen2.5-0.5B-Instruct-GGUF",
		"bartowski/Llama-3.2-1B-Instruct-GGUF",
		"NousResearch/Hermes-3-Llama-3.2-3B-GGUF",
		"mistralai/Ministral-3-3B-Instruct-2512-GGUF",
	}
	no := []string{
		"Qwen/Qwen2.5-0.5B-GGUF",
		"Qwen/Qwen2.5-Coder-1.5B-Instruct-GGUF",
		"Qwen/Qwen3-VL-2B-Instruct-GGUF",
		"someone/lishuai-Llama-3.2-1B-abliterated-GGUF",
	}
	for _, id := range yes {
		if !isToolCapableInstruct(id) {
			t.Errorf("harusnya lolos: %s", id)
		}
	}
	for _, id := range no {
		if isToolCapableInstruct(id) {
			t.Errorf("harusnya ditolak: %s", id)
		}
	}
}

func TestIsSpecialPurpose(t *testing.T) {
	if !isSpecialPurpose([]string{"gguf", "text-to-speech"}, "text-to-speech") {
		t.Error("audio/tts harus ditolak")
	}
	if !isSpecialPurpose(nil, "image-text-to-text") {
		t.Error("multimodal harus ditolak")
	}
	if isSpecialPurpose([]string{"gguf", "text-generation", "conversational"}, "text-generation") {
		t.Error("text-generation harus lolos")
	}
}

func TestFilterCachedByRAM(t *testing.T) {
	list := []Candidate{
		{RepoID: "small", SizeBytes: 500_000_000},
		{RepoID: "big", SizeBytes: 5_000_000_000},
	}
	got := filterCached(list, 2.0)
	if len(got) != 1 || got[0].RepoID != "small" {
		t.Fatalf("filterCached = %+v", got)
	}
}

func TestModelInfoGated(t *testing.T) {
	cases := []struct {
		raw  string
		want bool
	}{
		{``, false},
		{`false`, false},
		{`null`, false},
		{`true`, true},
		{`"auto"`, true},
		{`"manual"`, true},
	}
	for _, c := range cases {
		m := ModelInfo{Gated: []byte(c.raw)}
		if got := m.isGated(); got != c.want {
			t.Errorf("isGated(%q) = %v, mau %v", c.raw, got, c.want)
		}
	}
}
