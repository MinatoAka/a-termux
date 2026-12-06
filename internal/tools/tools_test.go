package tools

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadWriteFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hello.txt")
	if err := WriteFile(path, "halo termux"); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	got, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if got != "halo termux" {
		t.Fatalf("got %q", got)
	}
}

func TestListFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	out, err := ListFiles(dir)
	if err != nil {
		t.Fatalf("ListFiles: %v", err)
	}
	if !strings.Contains(out, "a.txt") || !strings.Contains(out, "b.txt") {
		t.Fatalf("unexpected listing: %q", out)
	}
}

func TestRunCommand(t *testing.T) {
	out, err := RunCommand("printf halo")
	if err != nil {
		t.Fatalf("RunCommand: %v", err)
	}
	if out != "halo" {
		t.Fatalf("got %q", out)
	}
}

func TestFetchURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("konten web"))
	}))
	defer srv.Close()

	// httptest uses 127.0.0.1 which is blocked by policy.
	if _, err := FetchURL(srv.URL); err == nil {
		t.Fatal("expected private/loopback URL to be rejected")
	}
}

func TestFetchURLRejectsScheme(t *testing.T) {
	if _, err := FetchURL("file:///etc/passwd"); err == nil {
		t.Fatal("expected file scheme to be rejected")
	}
}

func TestHTMLToText(t *testing.T) {
	in := `<html><head><style>body{color:red}</style></head><body><h1>Judul</h1><script>alert(1)</script><p>Halo &amp; dunia</p></body></html>`
	got := htmlToText(in)
	if strings.Contains(got, "<") || strings.Contains(got, "alert") || strings.Contains(got, "color:red") {
		t.Fatalf("tag/script/style belum dibuang: %q", got)
	}
	if !strings.Contains(got, "Judul") || !strings.Contains(got, "Halo & dunia") {
		t.Fatalf("teks penting hilang: %q", got)
	}
}
