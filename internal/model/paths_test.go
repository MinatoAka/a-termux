package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigValueUnderHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	abs := filepath.Join(home, ".local", "share", "a-termux", "models", "m.gguf")
	if got := ConfigValue(abs); got != filepath.Join("~", ".local", "share", "a-termux", "models", "m.gguf") {
		t.Fatalf("ConfigValue = %q", got)
	}
}

func TestConfigValueOutsideHome(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if got := ConfigValue("/opt/models/m.gguf"); got != "/opt/models/m.gguf" {
		t.Fatalf("ConfigValue = %q", got)
	}
}

func TestResolveModelPathTilde(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	full := filepath.Join(home, "m.gguf")
	if err := os.WriteFile(full, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := ResolveModelPath("~/m.gguf"); got != full {
		t.Fatalf("ResolveModelPath = %q, mau %q", got, full)
	}
}

func TestResolveModelPathFallbackToModelsDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := ModelsDir()
	name := "fallback.gguf"
	full := filepath.Join(dir, name)
	if err := os.WriteFile(full, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}

	// Path lama yang tidak valid harus jatuh ke ModelsDir()/nama-file.
	got := ResolveModelPath("/tidak/ada/" + name)
	if got != full {
		t.Fatalf("ResolveModelPath = %q, mau %q", got, full)
	}
}

func TestResolveModelPathExistingAbsolute(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	full := filepath.Join(home, "lain.gguf")
	if err := os.WriteFile(full, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := ResolveModelPath(full); got != full {
		t.Fatalf("ResolveModelPath = %q, mau %q", got, full)
	}
}
