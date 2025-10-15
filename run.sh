#!/bin/bash

echo "🎮 FPPD Jogo 2 - Verificando ambiente..."

# Verifica se estamos em um terminal interativo
if [ -t 0 ] && [ -t 1 ]; then
    echo "✅ Terminal interativo detectado!"
    echo "🚀 Iniciando o jogo..."
    echo ""
    echo "📋 Controles:"
    echo "   WASD - Mover"
    echo "   E - Interagir"
    echo "   ESC - Sair"
    echo ""
    echo "🎯 Objetivos:"
    echo "   - Colete moedas (💰) e power-ups"
    echo "   - Evite inimigos (☠️)"
    echo "   - Use portais (⚛️) para teletransporte"
    echo ""
    echo "Pressione qualquer tecla para continuar..."
    read -n 1
    
    # Executa o jogo
    ./fppd-jogo
else
    echo "❌ Terminal não interativo detectado!"
    echo ""
    echo "💡 Para jogar, você precisa:"
    echo "   1. Abrir um terminal real (Terminal.app, iTerm, etc.)"
    echo "   2. Navegar até a pasta do jogo:"
    echo "      cd $(pwd)"
    echo "   3. Executar: ./fppd-jogo"
    echo ""
    echo "🔧 Ou use um destes comandos:"
    echo "   - go run src/*.go"
    echo "   - ./build.sh"
    echo ""
    echo "⚠️  O jogo não funciona em IDEs ou ambientes sem terminal interativo"
fi




