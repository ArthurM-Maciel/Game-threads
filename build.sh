#!/bin/bash

echo "🎮 Compilando o jogo FPPD..."

# Verifica se estamos em um terminal interativo
if [ -t 0 ] && [ -t 1 ]; then
    echo "✅ Terminal interativo detectado"
    echo "🚀 Executando o jogo..."
    go run src/*.go
else
    echo "❌ Terminal não interativo detectado"
    echo "📦 Compilando para execução posterior..."
    go build -o fppd-jogo src/*.go
    if [ $? -eq 0 ]; then
        echo "✅ Compilação bem-sucedida!"
        echo "🎯 Para jogar, execute: ./fppd-jogo"
        echo "💡 Certifique-se de executar em um terminal interativo"
    else
        echo "❌ Erro na compilação"
        exit 1
    fi
fi




