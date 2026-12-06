package model

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// findGGUFPath chooses the best GGUF file path from tree entries.
func findGGUFPath(entries []FileEntry) string {
	for _, e := range entries {
		low := strings.ToLower(e.Path)
		if strings.HasSuffix(low, "-q4_k_m.gguf") || strings.HasSuffix(low, "q4_k_m.gguf") {
			return e.Path
		}
	}
	for _, e := range entries {
		low := strings.ToLower(e.Path)
		if strings.Contains(low, "q4") || strings.Contains(low, "q3_k_m") || strings.Contains(low, "q2_k") {
			return e.Path
		}
	}
	for _, e := range entries {
		if strings.HasSuffix(strings.ToLower(e.Path), ".gguf") {
			return e.Path
		}
	}
	return ""
}

func fileSize(entries []FileEntry, path string) int64 {
	for _, e := range entries {
		if e.Path == path {
			if e.Size > 0 {
				return e.Size
			}
			return e.LFS.Size
		}
	}
	return 0
}

// ModelInfo is metadata from HF API /api/models/{repoID}.
type ModelInfo struct {
	ID          string   `json:"id"`
	Downloads   int      `json:"downloads"`
	Likes       int      `json:"likes"`
	Tags        []string `json:"tags"`
	PipelineTag string   `json:"pipeline_tag"`
}

// Candidate represents a GGUF model entry discovered from HF API.
type Candidate struct {
	RepoID    string   `json:"repo_id"`
	ModelName string   `json:"name"`
	FilePath  string   `json:"file"` // path to the .gguf file (e.g., qwen2.5-0.5b-instruct-q4_k_m.gguf)
	SizeBytes int64    `json:"size_bytes"`
	Downloads int      `json:"downloads"`
	Likes     int      `json:"likes"`
	Tags      []string `json:"tags"`
}

// CachePath returns path to local model list cache.
func CachePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "/tmp"
	}
	return filepath.Join(home, ".config", "a-termux", "models_cache.json")
}

// SaveCache writes curated model list to local JSON cache.
func SaveCache(list []Candidate) error {
	dir := filepath.Dir(CachePath())
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(CachePath(), data, 0o600)
}

// LoadCache reads curated model list from local JSON cache.
func LoadCache() ([]Candidate, error) {
	path := CachePath()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var list []Candidate
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// Curate builds the filtered model list from candidate repos,
// returning only models that pass all 3 filters, sorted by popularity.
func Curate(ramAvailableGB float64) ([]Candidate, error) {
	candidates := []string{
		"Qwen/Qwen2.5-0.5B-Instruct-GGUF",
		"Qwen/Qwen2.5-1.5B-Instruct-GGUF",
		"Qwen/Qwen2.5-3B-Instruct-GGUF",
		"bartowski/Llama-3.2-1B-Instruct-GGUF",
		"bartowski/Llama-3.2-3B-Instruct-GGUF",
		"mistralai/Ministral-3-3B-Instruct-2512-GGUF",
	}

	var results []Candidate
	for _, repoID := range candidates {
		info, err := GetModelInfo(repoID)
		if err != nil {
			continue
		}
		if !SupportedFamily(repoID) {
			continue
		}
		if !IsInstruct(info.ID) {
			continue
		}

		entries, err := GetTree(repoID)
		if err != nil {
			continue
		}
		filePath := findGGUFPath(entries)
		if filePath == "" {
			continue
		}
		sizeBytes := fileSize(entries, filePath)
		if sizeBytes <= 0 {
			continue
		}
		if !FitsRAM(sizeBytes, ramAvailableGB) {
			continue
		}

		results = append(results, Candidate{
			RepoID:    info.ID,
			ModelName: info.ID,
			FilePath:  filePath,
			SizeBytes: sizeBytes,
			Downloads: info.Downloads,
			Likes:     info.Likes,
			Tags:      info.Tags,
		})
	}

	// Sort: popular models first (downloads + likes), then smaller size.
	sort.Slice(results, func(i, j int) bool {
		pi := results[i].Downloads + results[i].Likes
		pj := results[j].Downloads + results[j].Likes
		if pi != pj {
			return pi > pj
		}
		return results[i].SizeBytes < results[j].SizeBytes
	})

	if err := SaveCache(results); err != nil {
		// Non-fatal: cache failure shouldn't break listing.
		_ = err
	}
	return results, nil
}

// q4PathFor returns best-effort q4_k_m path guessed from repo ID.
func q4PathFor(repoID string) string {
	parts := strings.Split(repoID, "/")
	if len(parts) != 2 {
		return ""
	}
	name := strings.ToLower(parts[1])
	name = strings.ReplaceAll(name, "-GGUF", "")
	name = strings.ReplaceAll(name, "-gguf", "")
	return fmt.Sprintf("%s-q4_k_m.gguf", name)
}

// SupportedFamily returns true if repoID belongs to a known tool-capable instruct family.
func SupportedFamily(repoID string) bool {
	low := strings.ToLower(repoID)
	if strings.Contains(low, "qwen") {
		return true
	}
	if strings.Contains(low, "llama-3") || strings.Contains(low, "llama3") {
		return true
	}
	if strings.Contains(low, "hermes") {
		return true
	}
	if strings.Contains(low, "mistral") || strings.Contains(low, "ministral") {
		return true
	}
	return false
}

// IsInstruct returns true if model name suggests instruct/chat variant (not base).
func IsInstruct(name string) bool {
	n := strings.ToLower(name)
	if strings.Contains(n, "base") {
		return false
	}
	if strings.Contains(n, "instruct") || strings.Contains(n, "-it") || strings.Contains(n, "-chat") {
		return true
	}
	return true
}

// TagsMentionTool checks tags for tool/function-calling keywords.
func TagsMentionTool(tags []string) bool {
	for _, t := range tags {
		l := strings.ToLower(t)
		if strings.Contains(l, "tool") || strings.Contains(l, "function") {
			return true
		}
	}
	return false
}

// RamRequirementGB estimates RAM needed (file size * 1.2 for overhead/context).
func RamRequirementGB(sizeBytes int64) float64 {
	gb := float64(sizeBytes) / 1e9
	return gb * 1.2
}

// FitsRAM returns true if the model can be loaded within available RAM.
func FitsRAM(sizeBytes int64, ramAvailableGB float64) bool {
	return RamRequirementGB(sizeBytes) <= ramAvailableGB
}

// GetModelInfo fetches model metadata from Hugging Face (no API key for public models).
func GetModelInfo(repoID string) (*ModelInfo, error) {
	url := fmt.Sprintf("https://huggingface.co/api/models/%s", repoID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch info for %s: %w", repoID, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status %d for %s", resp.StatusCode, repoID)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var m ModelInfo
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, fmt.Errorf("failed to parse info for %s: %w", repoID, err)
	}
	return &m, nil
}

// GetTree fetches the file tree for a GGUF model repo from Hugging Face.
func GetTree(repoID string) ([]FileEntry, error) {
	url := fmt.Sprintf("https://huggingface.co/api/models/%s/tree/main", repoID)
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch tree for %s: %w", repoID, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status %d for %s", resp.StatusCode, repoID)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var entries []FileEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		return nil, fmt.Errorf("failed to parse tree for %s: %w", repoID, err)
	}
	return entries, nil
}

// FilterQ4KMM finds the first file matching -q4_k_m.gguf in the tree.
func FilterQ4KMM(entries []FileEntry) string {
	for _, e := range entries {
		low := strings.ToLower(e.Path)
		if strings.HasSuffix(low, "-q4_k_m.gguf") || strings.HasSuffix(low, "q4_k_m.gguf") {
			return e.Path
		}
	}
	return ""
}

// GetGGUFFileSize gets the size of the q4_k_m quantized file, or the largest qN_k_m if not found.
func GetGGUFFileSize(repoID string) (int64, error) {
	entries, err := GetTree(repoID)
	if err != nil {
		return 0, err
	}
	// First try to find exact -q4_k_m
	q4Path := FilterQ4KMM(entries)
	if q4Path != "" {
		for _, e := range entries {
			if e.Path == q4Path {
				if e.Size > 0 {
					return e.Size, nil
				}
				if e.LFS.Size > 0 {
					return e.LFS.Size, nil
				}
			}
		}
	}
	// Fallback: find any q4 file or any qN_k_m, use size
	for _, e := range entries {
		low := strings.ToLower(e.Path)
		if strings.Contains(low, "q4") || strings.Contains(low, "q3_k_m") || strings.Contains(low, "q2_k") {
			if e.Size > 0 {
				return e.Size, nil
			}
			if e.LFS.Size > 0 {
				return e.LFS.Size, nil
			}
		}
	}
	return 0, fmt.Errorf("no suitable GGUF file found in tree for %s", repoID)
}

type FileEntry struct {
	Path string `json:"path"`
	Size int64  `json:"size"` // reported by API (may be 0 for LFS)
	LFS  struct {
		OID  string `json:"oid"`
		Size int64  `json:"size"`
	} `json:"lfs,omitempty"`
}

type TreeResponse struct {
	Tree []FileEntry `json:"tree"`
}
