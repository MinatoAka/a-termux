package model

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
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
	ID          string          `json:"id"`
	Downloads   int             `json:"downloads"`
	Likes       int             `json:"likes"`
	Tags        []string        `json:"tags"`
	PipelineTag string          `json:"pipeline_tag"`
	Gated       json.RawMessage `json:"gated,omitempty"`
}

// isGated return true bila repo butuh persetujuan akses.
func (m ModelInfo) isGated() bool {
	s := strings.TrimSpace(string(m.Gated))
	return s != "" && s != "null" && s != "false"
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

const (
	maxModelParamsB = 4.0
	maxCandidates   = 18
	discoverWorkers = 6
)

// CurateResult adalah hasil kurasi beserta sumber datanya.
type CurateResult struct {
	Models    []Candidate
	FromCache bool
}

var paramRe = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*b(?:[-_./]|$)`)

// paramSizeB menebak ukuran parameter (dalam miliar) dari nama repo.
func paramSizeB(id string) (float64, bool) {
	matches := paramRe.FindAllStringSubmatch(id, -1)
	best := 0.0
	found := false
	for _, m := range matches {
		v, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			continue
		}
		if !found || v > best {
			best = v
			found = true
		}
	}
	return best, found
}

// isToolCapableInstruct menyaring model instruct umum yang mendukung tool.
func isToolCapableInstruct(id string) bool {
	n := strings.ToLower(id)
	for _, bad := range []string{
		"base", "coder", "math", "embed", "rerank", "abliterated", "uncensored",
		"-vl", "vision", "audio", "whisper", "tts",
	} {
		if strings.Contains(n, bad) {
			return false
		}
	}
	for _, good := range []string{"instruct", "-it", "chat", "hermes", "ministral"} {
		if strings.Contains(n, good) {
			return true
		}
	}
	return false
}

// isSpecialPurpose menolak model multimodal/embedding berdasarkan tag/pipeline.
func isSpecialPurpose(tags []string, pipeline string) bool {
	bad := []string{
		"audio", "speech", "text-to-speech", "automatic-speech-recognition",
		"voice", "asr", "ocr", "image-text-to-text", "text-to-image",
		"vision", "embedding", "rerank", "feature-extraction",
	}
	p := strings.ToLower(pipeline)
	for _, b := range bad {
		if b == p {
			return true
		}
	}
	for _, t := range tags {
		lt := strings.ToLower(t)
		for _, b := range bad {
			if strings.Contains(lt, b) {
				return true
			}
		}
	}
	return false
}

// searchHFModels memanggil HF model listing API (publik, tanpa key).
func searchHFModels(search string, limit int) ([]ModelInfo, error) {
	u := fmt.Sprintf("https://huggingface.co/api/models?filter=gguf&sort=downloads&direction=-1&limit=%d&search=%s",
		limit, url.QueryEscape(search))
	resp, err := http.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HF search status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	var infos []ModelInfo
	if err := json.Unmarshal(body, &infos); err != nil {
		return nil, err
	}
	return infos, nil
}

// seedRepos adalah daftar cadangan bila pencarian dinamis gagal/kosong.
func seedRepos() []ModelInfo {
	ids := []string{
		"Qwen/Qwen2.5-0.5B-Instruct-GGUF",
		"Qwen/Qwen2.5-1.5B-Instruct-GGUF",
		"Qwen/Qwen2.5-3B-Instruct-GGUF",
		"bartowski/Llama-3.2-1B-Instruct-GGUF",
		"bartowski/Llama-3.2-3B-Instruct-GGUF",
		"mistralai/Ministral-3-3B-Instruct-2512-GGUF",
	}
	out := make([]ModelInfo, 0, len(ids))
	for _, id := range ids {
		out = append(out, ModelInfo{ID: id})
	}
	return out
}

// discoverModels mencari kandidat dinamis dari HF.
func discoverModels() ([]ModelInfo, error) {
	var all []ModelInfo
	var firstErr error
	for _, q := range []string{"instruct", "hermes"} {
		infos, err := searchHFModels(q, 300)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		all = append(all, infos...)
	}
	if len(all) == 0 {
		if firstErr == nil {
			firstErr = fmt.Errorf("pencarian HF tidak mengembalikan hasil")
		}
		return nil, firstErr
	}

	seen := make(map[string]bool, len(all))
	var out []ModelInfo
	for _, m := range all {
		if m.ID == "" || seen[m.ID] {
			continue
		}
		seen[m.ID] = true
		if !SupportedFamily(m.ID) || !isToolCapableInstruct(m.ID) || m.isGated() {
			continue
		}
		if isSpecialPurpose(m.Tags, m.PipelineTag) {
			continue
		}
		if sizeB, ok := paramSizeB(m.ID); ok && sizeB > maxModelParamsB {
			continue
		}
		out = append(out, m)
	}

	sort.Slice(out, func(i, j int) bool {
		pi := out[i].Downloads + out[i].Likes
		pj := out[j].Downloads + out[j].Likes
		if pi != pj {
			return pi > pj
		}
		return out[i].ID < out[j].ID
	})
	if len(out) > maxCandidates {
		out = out[:maxCandidates]
	}
	return out, nil
}

// processInfos mengambil tree tiap repo (paralel) dan menyusun Candidate.
func processInfos(infos []ModelInfo, ramAvailableGB float64) ([]Candidate, bool) {
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, discoverWorkers)

	var results []Candidate
	anySuccess := false

	for _, info := range infos {
		info := info
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			entries, err := GetTree(info.ID)
			if err != nil {
				return
			}
			mu.Lock()
			anySuccess = true
			mu.Unlock()

			filePath := findGGUFPath(entries)
			if filePath == "" {
				return
			}
			sizeBytes := fileSize(entries, filePath)
			if sizeBytes <= 0 || !FitsRAM(sizeBytes, ramAvailableGB) {
				return
			}

			cand := Candidate{
				RepoID:    info.ID,
				ModelName: info.ID,
				FilePath:  filePath,
				SizeBytes: sizeBytes,
				Downloads: info.Downloads,
				Likes:     info.Likes,
				Tags:      info.Tags,
			}
			mu.Lock()
			results = append(results, cand)
			mu.Unlock()
		}()
	}
	wg.Wait()

	sort.Slice(results, func(i, j int) bool {
		pi := results[i].Downloads + results[i].Likes
		pj := results[j].Downloads + results[j].Likes
		if pi != pj {
			return pi > pj
		}
		return results[i].SizeBytes < results[j].SizeBytes
	})
	return results, anySuccess
}

// filterCached menyaring cache lama berdasarkan RAM yang tersedia sekarang.
func filterCached(list []Candidate, ramAvailableGB float64) []Candidate {
	out := make([]Candidate, 0, len(list))
	for _, c := range list {
		if c.SizeBytes > 0 && !FitsRAM(c.SizeBytes, ramAvailableGB) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// Curate builds the filtered model list, sorted by popularity.
func Curate(ramAvailableGB float64) ([]Candidate, error) {
	res, err := CurateDetailed(ramAvailableGB)
	return res.Models, err
}

// CurateDetailed seperti Curate, tapi juga melaporkan bila memakai cache offline.
func CurateDetailed(ramAvailableGB float64) (CurateResult, error) {
	infos, err := discoverModels()
	if err != nil || len(infos) == 0 {
		infos = seedRepos()
	}

	if len(infos) > 0 {
		results, anySuccess := processInfos(infos, ramAvailableGB)
		if len(results) > 0 {
			_ = SaveCache(results)
			return CurateResult{Models: results}, nil
		}
		if anySuccess {
			// HF terjangkau, tapi tidak ada model yang lolos filter RAM.
			return CurateResult{Models: nil}, nil
		}
	}

	// Jaringan gagal / tidak ada hasil: pakai cache terakhir.
	cached, cacheErr := LoadCache()
	if cacheErr == nil {
		if filtered := filterCached(cached, ramAvailableGB); len(filtered) > 0 {
			return CurateResult{Models: filtered, FromCache: true}, nil
		}
	}
	if err != nil {
		return CurateResult{}, fmt.Errorf("gagal ambil daftar model dari HF dan cache kosong: %w", err)
	}
	return CurateResult{}, fmt.Errorf("tidak ada model yang cocok dan cache kosong")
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
