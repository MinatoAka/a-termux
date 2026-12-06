package llama

import (
	"os"
	"path/filepath"
	"strings"
)

// binDir mengembalikan folder tempat llama-server, llama-cli, dan shared libs
// hasil build disalin.
func binDir() string {
	if p := os.Getenv("A_TERMUX_LLAMA_BIN_DIR"); p != "" {
		return p
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".local", "share", "a-termux", "bin")
	}
	return "/root/.local/share/a-termux/bin"
}

// Binary mencari binary llama.cpp di folder bin, fallback ke PATH.
func Binary(name string) string {
	cand := filepath.Join(binDir(), name)
	if _, err := os.Stat(cand); err == nil {
		return cand
	}
	return name
}

// libEnv menyiapkan environment dengan LD_LIBRARY_PATH ke folder bin, supaya
// binary dinamis menemukan libllama*.so / libggml*.so di sebelahnya.
func libEnv() []string {
	dir := binDir()
	if old := os.Getenv("LD_LIBRARY_PATH"); old != "" {
		dir = dir + ":" + old
	}

	env := make([]string, 0, len(os.Environ())+1)
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "LD_LIBRARY_PATH=") {
			continue
		}
		env = append(env, e)
	}
	return append(env, "LD_LIBRARY_PATH="+dir)
}
