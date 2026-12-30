#/bin/bash
set -euo pipefail

APP="serverbot-telegram-go"
OUTDIR="build"

ARCH_RAW="$(uname -m)"
case "$ARCH_RAW" in
  x86_64|amd64)
    ARCH="amd64"
    ;;
  aarch64|arm64)
    ARCH="arm64"
    ;;
  *)
    echo "Arquitectura no soportada: $ARCH_RAW" >&2
    exit 1
    ;;
esac

mkdir -p "$OUTDIR"

echo "Compilando para Linux ($ARCH)..."
GOOS=linux GOARCH="$ARCH" go build -o "$OUTDIR/${APP}" .
echo "✔ $OUTDIR/${APP}"

#echo "Compilando para Linux (arm64)..."
#GOOS=linux GOARCH=arm64 go build -o "$OUTDIR/${APP}" .
#echo "✔ $OUTDIR/${APP}"

#echo "Compilando para Windows (amd64)..."
#GOOS=windows GOARCH=amd64 go build -o "$OUTDIR/${APP}.exe" .
#echo "✔ $OUTDIR/${APP}.exe"

echo "copia de .env"
cp ./src/controladores/env/env.copia $OUTDIR/.env
echo "✔ $OUTDIR/.env"

echo ""
echo "Binarios generados en ./$OUTDIR/"⏎  