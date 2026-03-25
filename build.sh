#!/bin/bash
set -e

echo "=============================="
echo " KangPaket - Build Linux/macOS"
echo "=============================="

mkdir -p dist
go build -ldflags="-s -w" -o dist/KangPaket .

echo ""
if [ -f dist/KangPaket ]; then
    SIZE=$(stat -f%z dist/KangPaket 2>/dev/null || stat -c%s dist/KangPaket)
    echo "[OK] Build sukses: dist/KangPaket"
    echo "[INFO] Ukuran: $SIZE bytes"
else
    echo "[GAGAL] binary tidak ditemukan"
    exit 1
fi
