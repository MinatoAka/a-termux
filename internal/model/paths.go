package model

import (
	"os"
	"path/filepath"
	"strings"
)

// ResolveModelPath mengubah path model dari config menjadi path yang valid di
// mesin saat ini. Dukungan:
//   - path absolut (dipakai bila ada)
//   - path berawalan "~/" (di-expand ke home sekarang)
//   - fallback ke ModelsDir()/nama-file bila path lama tidak ada
//     (mis. config lama menyimpan "/root/..." tapi app jalan sebagai user Termux)
func ResolveModelPath(p string) string {
	if p == "" {
		return ""
	}

	if p == "~" {
		if home, err := os.UserHomeDir(); err == nil {
			p = home
		}
	} else if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, p[2:])
		}
	}

	if _, err := os.Stat(p); err == nil {
		return p
	}

	// Fallback: cari berdasarkan nama file di folder models milik user aktif.
	if base := filepath.Base(p); base != "" && base != "." && base != string(filepath.Separator) {
		cand := filepath.Join(ModelsDir(), base)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return p
}

// ConfigValue mengubah path absolut menjadi bentuk portabel "~/..." bila file
// berada di dalam home user saat ini. Selain itu dikembalikan apa adanya.
func ConfigValue(abs string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return abs
	}
	rel, err := filepath.Rel(home, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return abs
	}
	return filepath.Join("~", rel)
}
