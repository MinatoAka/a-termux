package model

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LocalModel mewakili file GGUF yang sudah ada di folder models lokal.
type LocalModel struct {
	Name      string // nama file
	Path      string // path absolut
	SizeBytes int64
}

// ListLocalModels mendaftar file *.gguf di folder models lokal, urut nama.
func ListLocalModels() ([]LocalModel, error) {
	dir := ModelsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []LocalModel
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(e.Name()), ".gguf") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, LocalModel{
			Name:      e.Name(),
			Path:      filepath.Join(dir, e.Name()),
			SizeBytes: info.Size(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// DeleteModel menghapus file model GGUF di path tertentu. Menolak menghapus
// path di luar folder models lokal agar tidak salah hapus file lain.
func DeleteModel(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	modelsAbs, err := filepath.Abs(ModelsDir())
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(modelsAbs, abs)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return fmt.Errorf("menolak hapus file di luar folder models: %s", abs)
	}
	if !strings.HasSuffix(strings.ToLower(abs), ".gguf") {
		return fmt.Errorf("bukan file GGUF: %s", abs)
	}
	if _, err := os.Stat(abs); err != nil {
		return fmt.Errorf("file tidak ditemukan: %s", abs)
	}
	return os.Remove(abs)
}
