@echo off
echo ==============================
echo  KangPaket - Build Windows EXE
echo ==============================

if not exist dist mkdir dist

go build -ldflags="-H windowsgui -s -w" -o dist\KangPaket.exe .

echo.
if exist dist\KangPaket.exe (
    echo [OK] Build sukses: dist\KangPaket.exe
    for %%A in (dist\KangPaket.exe) do echo [INFO] Ukuran: %%~zA bytes
) else (
    echo [GAGAL] exe tidak ditemukan
    exit /b 1
)
