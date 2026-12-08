# a-termux

Agent AI terminal offline untuk Android lewat **proot-distro** (lingkungan Linux
di dalam Termux). Tanpa Ollama, tanpa cloud, dan tanpa API key. Model GGUF dari
Hugging Face dijalankan lewat `llama.cpp`.

> **Penting:** proyek ini **belum berjalan normal di Termux native**. Build dan
> runtime `llama.cpp` paling stabil di dalam proot-distro (Debian/Ubuntu).
> Jalankan semua perintah di bawah dari shell proot, bukan shell Termux asli.

## Kenapa proot, bukan Termux native?

- `llama.cpp` di Termux native memakai Bionic libc; sering gagal build atau
  crash saat runtime karena perbedaan toolchain di AArch64.
- Di proot-distro tersedia glibc + toolchain standar (`apt`, `gcc`/`clang`,
  `cmake`), jadi build dan shared library `llama.cpp` lebih konsisten.
- Binary `a-termux` sendiri tetap Go murni (`CGO_ENABLED=0`), tapi butuh
  `llama-server` hasil build proot untuk inferensi model.

## Fitur

- Loop chat interaktif dengan model lokal.
- Deteksi perangkat: RAM total & tersedia, core CPU, arsitektur, sisa penyimpanan.
- Rekomendasi model ≤4B yang lolos 3 filter:
  1. Muat di RAM perangkat (utamakan Q4_K_M).
  2. Mendukung tool/function calling.
  3. Format output JSON untuk pemanggilan tool.
- Kandidat model dicari **dinamis** dari HF Search API (`instruct` + `hermes`,
  filter `gguf`, urut downloads) — bukan daftar repo hardcoded.
- Cache daftar model terakhir di `~/.config/a-termux/models_cache.json`;
  dipakai otomatis sebagai fallback saat offline.
- Download GGUF langsung dari Hugging Face dengan progress.
- Chat + tool calling lewat `llama-server` (HTTP OpenAI-compatible, `--jinja`).
- Tools yang dijalankan Go: `read_file`, `write_file`, `list_files`,
  `run_command`, `fetch_url` (HTML otomatis diubah jadi teks).

## Install cepat (proot-distro)

Di **Termux asli**, pasang proot-distro lalu masuk ke Debian:

```bash
pkg install -y proot-distro
proot-distro install debian
proot-distro login debian
```

Di dalam shell Debian (proot), install dependency lalu jalankan installer:

```bash
apt update
apt install -y git cmake make clang golang
git clone https://github.com/MinatoAka/a-termux.git
cd a-termux
bash install.sh
```

`install.sh` akan: cek dependency, build `llama.cpp`, build binary `a-termux`,
lalu memasangnya ke `$PREFIX/bin` atau `~/.local/bin` (kalau `$PREFIX` kosong).
Pastikan folder itu ada di `PATH`.

> `bash install.sh` dan `./install.sh` sama-sama bisa (shebang memakai
> `#!/usr/bin/env bash`). Kalau file belum executable, jalankan
> `chmod +x install.sh` dulu.

Opsi:

```bash
bash install.sh --skip-llama    # lewati build llama.cpp (sudah ada)
bash install.sh --force-llama   # paksa build ulang llama.cpp
bash install.sh --prefix DIR    # pasang binary ke DIR lain
```

Setelah itu jalankan `a-termux` (masih di dalam proot), lalu `list` →
`download <n>` → mulai bertanya.

## Build manual

### llama.cpp

Di dalam proot (Debian/Ubuntu):

```bash
apt install -y git cmake make clang
bash scripts/build_llamacpp.sh
```

Script membangun `llama-cli` dan `llama-server`, lalu menyalin binary **beserta
shared library** (`libllama*`, `libggml*`, `libmtmd*`) ke
`~/.local/share/a-termux/bin/`. Agent otomatis menyetel `LD_LIBRARY_PATH` ke
folder itu saat menjalankan server.

## Build agent

```bash
go build -o a-termux ./cmd/a-termux
```

## Menjalankan

Jalankan dari shell proot (bukan Termux native):

```bash
./a-termux
```

Perintah di dalam chat: `help`, `list`, `download <n>`, `model`, `local`,
`delete <n>`, `use <path.gguf>`, `modelfile`, `edit`, `exit`.

### Menu manajemen

- `local` — daftar file GGUF yang sudah ada di `~/.local/share/a-termux/models`.
- `delete` — tampilkan daftar model lokal; `delete <index>` menghapus model
  (minta konfirmasi `y`). Kalau model aktif ikut terhapus, config dikosongkan
  dan `llama-server` dimatikan.
- `modelfile` — info model aktif, path config, dan folder model.
  `modelfile <path-atau-nama>` mengganti model aktif (nama file dicari di
  folder models) lalu memuat ulang server.
- `edit` — lihat prompt sistem agent saat ini.
  `edit <teks>` mengganti prompt sistem (disimpan di `config.json`).
  `edit reset` mengembalikan ke prompt bawaan.

## Troubleshooting

**"Model aktif tidak ditemukan"** — model GGUF tidak ikut di repo (ukurannya
ratusan MB). Di dalam `a-termux`:

```
model            # lihat path model aktif & statusnya
list             # daftar model yang cocok
download 1       # unduh model (index dari list)
use ~/model.gguf # pakai file GGUF lokal yang sudah ada
```

Path model di config disimpan portabel (`~/...`) dan otomatis dicari ulang di
folder `~/.local/share/a-termux/models` bila path lama tidak valid. Jadi config
yang dibuat di home berbeda tetap bisa dipakai.

## Struktur

```
install.sh          installer satu perintah untuk proot-distro
cmd/a-termux/       entry point
internal/device/    deteksi perangkat
internal/model/     kurasi, cache, download GGUF
internal/llama/     wrapper llama-server + client chat completion
internal/tools/     implementasi tools
internal/chat/      orchestrator model + tool calling (definisi tool)
scripts/            build llama.cpp
```

## Batasan

- Hanya didukung di **proot-distro**; Termux native belum didukung.
- Model harus ≤4B param.
- Tool `fetch_url` menolak skema selain http/https dan host privat/loopback.
- `run_command` menjalankan perintah shell lokal dengan hak akses user aktif
  (di dalam proot).
