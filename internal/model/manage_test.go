package model

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListLocalModels(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := ModelsDir()
	good := filepath.Join(dir, "a.gguf")
	if err := os.WriteFile(good, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	// file non-gguf harus diabaikan
	if err := os.WriteFile(filepath.Join(dir, "catatan.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := ListLocalModels()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "a.gguf" {
		t.Fatalf("ListLocalModels = %+v", got)
	}
}

func TestDeleteModelInModelsDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	path := filepath.Join(ModelsDir(), "hapus.gguf")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := DeleteModel(path); err != nil {
		t.Fatalf("DeleteModel: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("file seharusnya sudah terhapus")
	}
}

func TestDeleteModelRejectsOutside(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	outside := filepath.Join(t.TempDir(), "lain.gguf")
	if err := os.WriteFile(outside, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := DeleteModel(outside); err == nil {
		t.Fatal("DeleteModel seharusnya menolak file di luar folder models")
	}
}

func TestDeleteModelRejectsNonGGUF(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	path := filepath.Join(ModelsDir(), "penting.txt")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := DeleteModel(path); err == nil {
		t.Fatal("DeleteModel seharusnya menolak file non-GGUF")
	}
}
