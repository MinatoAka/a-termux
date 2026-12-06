# a-termux

Agent AI terminal offline untuk Termux/Android. Berjalan native (tanpa proot),
tanpa Ollama, tanpa cloud, dan tanpa API key. Model GGUF dari Hugging Face
dijalankan lewat `llama.cpp`.

## Fitur

- Loop chat interaktif dengan model lokal.
- Deteksi perangkat: RAM total & tersedia, core CPU, arsitektur, sisa penyimpanan.
- Rekomendasi model ≤4B yang lolos 3 filter:
  1. Muat di RAM perangkat (utamakan Q4_K_M).
  2. Mendukung tool/function calling.
  3. Format output JSON untuk pemanggilan tool.
- Download GGUF langsung dari Hugging Face dengan progress.
- Chat + tool calling lewat `llama-server` (HTTP OpenAI-compatible, `--jinja`).
- Tools yang dijalankan Go: `read_file`, `write_file`, `list_files`,
  `run_command`, `fetch_url` (HTML otomatis diubah jadi teks).

## Build llama.cpp

```bash
pkg install -y git cmake make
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

```bash
./a-termux
```

Perintah di dalam chat: `help`, `list`, `download <n>`, `exit`.

## Struktur

```
cmd/a-termux/       entry point
internal/device/    deteksi perangkat
internal/model/     kurasi, cache, download GGUF
internal/llama/     wrapper llama-server + client chat completion
internal/tools/     implementasi tools
internal/chat/      orchestrator model + tool calling (definisi tool)
scripts/            build llama.cpp
```

## Batasan

- Model harus ≤4B param.
- Tool `fetch_url` menolak skema selain http/https dan host privat/loopback.
- `run_command` menjalankan perintah shell lokal dengan hak akses user Termux.
