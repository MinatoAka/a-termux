#!/usr/bin/env bash
# scripts/build_llamacpp.sh
# Build llama.cpp native (Termux/Android arm64), lalu salin llama-cli,
# llama-server, dan shared library ke ~/.local/share/a-termux/bin.
set -euo pipefail

WORKDIR="$(cd "$(dirname "$0")/.." && pwd)"
BINDIR="${HOME}/.local/share/a-termux/bin"

cd "$WORKDIR"

if [ ! -d "llama.cpp" ]; then
    git clone --depth 1 https://github.com/ggml-org/llama.cpp.git llama.cpp
else
    echo "llama.cpp sudah ada, memakai checkout yang ada."
fi

cd llama.cpp
cmake -B build -DCMAKE_BUILD_TYPE=Release
cmake --build build -j"$(nproc)"

mkdir -p "$BINDIR"
cp -f build/bin/llama-cli build/bin/llama-server "$BINDIR"/

# Build default llama.cpp bersifat dinamis: salin libllama*/libggml*/libmtmd*.
cp -f build/bin/*.so build/bin/*.so.* "$BINDIR"/ 2>/dev/null || true

echo "Build selesai."
echo "Binary & libs disalin ke: $BINDIR"
echo "Override lokasi dengan env A_TERMUX_LLAMA_BIN_DIR bila perlu."
