#!/usr/bin/env bash
# install.sh - installer a-termux untuk proot-distro (Debian/Ubuntu) di Termux.
#
# Pemakaian:
#   bash install.sh                 # install normal
#   bash install.sh --skip-llama    # lewati build llama.cpp (sudah ada)
#   bash install.sh --force-llama   # paksa build ulang llama.cpp
#   bash install.sh --prefix DIR    # pasang binary ke DIR (default: $PREFIX/bin)
#   bash install.sh --help
set -euo pipefail

REPO_DIR="$(cd "$(dirname "$0")" && pwd)"
BIN_NAME="a-termux"
LLAMA_BIN_DIR="${HOME}/.local/share/a-termux/bin"
SKIP_LLAMA=0
FORCE_LLAMA=0
PREFIX_BIN="${PREFIX:-$HOME/.local}/bin"

log()  { printf '\033[1;32m==>\033[0m %s\n' "$*"; }
warn() { printf '\033[1;33m!!\033[0m %s\n' "$*" >&2; }
die()  { printf '\033[1;31mxx\033[0m %s\n' "$*" >&2; exit 1; }

usage() {
    sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'
    exit 0
}

while [ $# -gt 0 ]; do
    case "$1" in
        --skip-llama)  SKIP_LLAMA=1 ;;
        --force-llama) FORCE_LLAMA=1 ;;
        --prefix)      [ $# -ge 2 ] || die "--prefix butuh argumen"; PREFIX_BIN="$2"; shift ;;
        -h|--help)     usage ;;
        *)             die "argumen tidak dikenal: $1 (pakai --help)" ;;
    esac
    shift
done

# --- 1. Deteksi lingkungan ---
if [ -n "${TERMUX_VERSION:-}" ] || [ -d "/data/data/com.termux/files/usr" ]; then
    warn "Terdeteksi Termux native. Proyek ini lebih stabil di proot-distro."
    warn "Lihat README bagian 'Install cepat (proot-distro)'."
fi

# --- 2. Cek & pasang dependency ---
missing=()
for c in git cmake make go clang; do
    command -v "$c" >/dev/null 2>&1 || missing+=("$c")
done

if [ ${#missing[@]} -gt 0 ]; then
    log "Dependency belum lengkap: ${missing[*]}"
    pkgs=()
    for c in "${missing[@]}"; do
        case "$c" in
            go) pkgs+=("golang") ;;
            *)  pkgs+=("$c") ;;
        esac
    done
    if command -v apt-get >/dev/null 2>&1; then
        log "Menjalankan: apt-get install -y ${pkgs[*]}"
        apt-get update -y || true
        apt-get install -y "${pkgs[@]}"
    elif command -v pkg >/dev/null 2>&1; then
        log "Menjalankan: pkg install -y ${pkgs[*]}"
        pkg update -y || true
        pkg install -y "${pkgs[@]}"
    else
        die "Tidak ada apt-get/pkg. Install manual: ${missing[*]}"
    fi
else
    log "Semua dependency sudah ada."
fi

# --- 3. Build llama.cpp (llama-server + libs) ---
if [ "$SKIP_LLAMA" -eq 1 ]; then
    log "Melewati build llama.cpp (--skip-llama)."
elif [ "$FORCE_LLAMA" -eq 0 ] && [ -x "$LLAMA_BIN_DIR/llama-server" ]; then
    log "llama-server sudah ada di $LLAMA_BIN_DIR (lewati; pakai --force-llama untuk rebuild)."
else
    log "Build llama.cpp (butuh beberapa menit)..."
    bash "$REPO_DIR/scripts/build_llamacpp.sh"
fi

if [ ! -x "$LLAMA_BIN_DIR/llama-server" ]; then
    warn "llama-server tidak ditemukan di $LLAMA_BIN_DIR."
    warn "Chat belum bisa jalan sampai llama.cpp dibuild: bash scripts/build_llamacpp.sh"
else
    log "llama-server siap: $LLAMA_BIN_DIR/llama-server"
fi

# --- 4. Build binary a-termux ---
log "Build $BIN_NAME..."
cd "$REPO_DIR"
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$BIN_NAME" ./cmd/a-termux

# --- 5. Pasang ke PATH ---
mkdir -p "$PREFIX_BIN"
cp -f "$BIN_NAME" "$PREFIX_BIN/$BIN_NAME"
chmod 0755 "$PREFIX_BIN/$BIN_NAME"
log "Terpasang di: $PREFIX_BIN/$BIN_NAME"

case ":$PATH:" in
    *":$PREFIX_BIN:"*) ;;
    *) warn "Folder $PREFIX_BIN belum ada di PATH. Tambahkan: export PATH=\"$PREFIX_BIN:\$PATH\"" ;;
esac

# --- 6. Selesai ---
cat <<EOF

$(log "Instalasi selesai!")
Jalankan dari shell proot:  $BIN_NAME
Di dalam chat:  list  ->  download <n>  ->  mulai bertanya
Model & runtime disimpan di: ~/.local/share/a-termux
Catatan: Termux native belum didukung; pakai proot-distro.
EOF
