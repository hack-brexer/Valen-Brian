#!/bin/sh
# Compila Sincronizador.exe para Windows (se puede hacer desde Linux o Mac con Go instalado).
set -e
cd "$(dirname "$0")"
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H windowsgui -s -w" -o Sincronizador.exe .
echo "Listo: $(pwd)/Sincronizador.exe"
