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
