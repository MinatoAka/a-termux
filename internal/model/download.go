package model

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Config is persistent agent config saved locally.
type Config struct {
	ActiveModel string `json:"active_model"` // local path to GGUF file
}

// ConfigPath returns path to config file.
func ConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "/tmp"
	}
	return filepath.Join(home, ".config", "a-termux", "config.json")
}

// LoadConfig reads config.
func LoadConfig() Config {
	path := ConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}
	}
	var c Config
	_ = json.Unmarshal(data, &c)
	return c
}

// SaveConfig writes config.
func SaveConfig(c Config) error {
	dir := filepath.Dir(ConfigPath())
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigPath(), data, 0o600)
}

// ModelsDir returns local models folder.
func ModelsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "/tmp"
	}
	dir := filepath.Join(home, ".local", "share", "a-termux", "models")
	os.MkdirAll(dir, 0o750)
	return dir
}

// FindQ4KMMPath returns best q4_k_m path from tree entries.
func FindQ4KMMPath(entries []FileEntry) string {
	lowEntries := make([]FileEntry, len(entries))
	for i := range entries {
		lowEntries[i] = entries[i]
	}
	for _, e := range entries {
		low := strings.ToLower(e.Path)
		if strings.HasSuffix(low, "-q4_k_m.gguf") || strings.HasSuffix(low, "q4_k_m.gguf") {
			return e.Path
		}
	}
	return ""
}

// ResolveDownload returns (filePath, sizeBytes) for the q4_k_m file in repo.
func ResolveDownload(repoID string) (string, int64, error) {
	entries, err := GetTree(repoID)
	if err != nil {
		return "", 0, err
	}
	path := FindQ4KMMPath(entries)
	if path == "" {
		return "", 0, fmt.Errorf("no q4_k_m GGUF file found in %s", repoID)
	}
	for _, e := range entries {
		if e.Path == path {
			size := e.Size
			if size == 0 && e.LFS.Size > 0 {
				size = e.LFS.Size
			}
			return path, size, nil
		}
	}
	return "", 0, fmt.Errorf("file %s not found in tree for %s", path, repoID)
}

// DownloadGGUF downloads a GGUF file from HF to local models dir with progress.
func DownloadGGUF(repoID, filePath string) (string, error) {
	sizeBytes, err := ResolveDownloadSize(repoID, filePath)
	if err != nil {
		return "", err
	}

	dir := ModelsDir()
	dest := filepath.Join(dir, filepath.Base(filePath))
	out, err := os.Create(dest)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer out.Close()

	url := fmt.Sprintf("https://huggingface.co/%s/resolve/main/%s?download=true", repoID, filePath)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	pr := &progressReader{reader: resp.Body, total: sizeBytes, onUpdate: func(d int64) {
		fmt.Printf("\rDownloading %.1f%% (%d / %d bytes)", 100.0*float64(d)/float64(sizeBytes), d, sizeBytes)
	}}
	defer fmt.Println()
	if _, err := io.Copy(out, pr); err != nil {
		return "", err
	}
	fmt.Println()
	return dest, nil
}

// ResolveDownloadSize gets file size from tree, returns 0 if unknown.
func ResolveDownloadSize(repoID, filePath string) (int64, error) {
	entries, err := GetTree(repoID)
	if err != nil {
		return 0, err
	}
	for _, e := range entries {
		if e.Path == filePath {
			if e.Size > 0 {
				return e.Size, nil
			}
			return e.LFS.Size, nil
		}
	}
	return 0, fmt.Errorf("file %s not found in tree", filePath)
}

type progressReader struct {
	reader   io.Reader
	total    int64
	onUpdate func(int64)
	read     int64
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.reader.Read(b)
	p.read += int64(n)
	if p.onUpdate != nil {
		p.onUpdate(p.read)
	}
	return n, err
}
