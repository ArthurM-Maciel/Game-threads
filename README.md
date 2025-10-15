# 🎮 FPPD Jogo 2 - Jogo de Terminal em Go

Este projeto é um jogo de aventura desenvolvido em Go que roda no terminal usando a biblioteca [termbox-go](https://github.com/nsf/termbox-go). O jogador controla um personagem que explora um mapa, coleta itens, usa power-ups e evita inimigos!

## ✨ Novas Funcionalidades

- **Sistema de Vida**: Você tem 3 vidas ❤️
- **Sistema de Pontuação**: Colete moedas e power-ups para ganhar pontos 💰
- **Power-ups Diversos**:
  - ⚡ **Velocidade**: Move 2x mais rápido por 8 segundos
  - 👻 **Invisibilidade**: Inimigos não te veem por 10 segundos
  - ❤️ **Vida**: Restaura 1 vida
  - 💎 **Pontos**: Ganha 50 pontos extras
- **Sistema de Objetivos**: Complete missões para progredir 🎯
- **Inimigos Inteligentes**: Patrulham e perseguem o jogador ☠️
- **Portais**: Teletransporte entre diferentes áreas ⚛️

## Como funciona

- O mapa é carregado de um arquivo `.txt` contendo caracteres que representam diferentes elementos do jogo.
- O personagem se move com as teclas **W**, **A**, **S**, **D**.
- Pressione **E** para interagir com portais e outros elementos.
- Pressione **ESC** para sair do jogo.
- Colete moedas (💰) e power-ups para ganhar pontos!
- Evite inimigos (☠️) ou use invisibilidade para passar por eles.

### Controles

| Tecla | Ação                |
| ----- | ------------------- |
| W     | Mover para cima     |
| A     | Mover para esquerda |
| S     | Mover para baixo    |
| D     | Mover para direita  |
| E     | Interagir           |
| ESC   | Sair do jogo        |

## 🚀 Como rodar o jogo

### Opção 1: Compilação e execução direta

```bash
# Instalar dependências
go get github.com/nsf/termbox-go

# Compilar o jogo
go build -o fppd-jogo src/*.go

# Executar (em um terminal interativo)
./fppd-jogo
```

### Opção 2: Usando o script de build

```bash
# Dar permissão de execução
chmod +x build.sh

# Executar o script
./build.sh
```

### Opção 3: Execução direta com Go

```bash
# Em um terminal interativo
go run src/*.go
```

## ⚠️ Importante

- **O jogo precisa ser executado em um terminal interativo** (não funciona em IDEs ou ambientes sem terminal)
- Certifique-se de ter o arquivo `mapa.txt` na pasta `src/`
- Use um terminal que suporte caracteres Unicode para ver os emojis corretamente

## 📁 Estrutura do projeto

- **main.go** — Ponto de entrada e loop principal do jogo
- **interface.go** — Interface gráfica e renderização com termbox
- **jogo.go** — Estruturas de dados e lógica do estado do jogo
- **personagem.go** — Ações e controles do jogador
- **inimigo.go** — IA dos inimigos e sistema de patrulha
- **powerup.go** — Sistema de power-ups e itens
- **portal.go** — Sistema de portais e teletransporte
- **mapa.txt** — Arquivo do mapa do jogo

## 🎯 Objetivos do Jogo

1. **Colete 10 moedas (💰)** - Ganhe pontos coletando moedas
2. **Use 3 portais diferentes** - Explore usando os portais
3. **Colete 5 power-ups** - Use diferentes tipos de power-ups
4. **Evite inimigos por 30 segundos** - Sobreviva aos inimigos

## 🏆 Sistema de Pontuação

- **Moeda (💰)**: +5 pontos
- **Power-up de Velocidade (⚡)**: +10 pontos
- **Power-up de Invisibilidade (👻)**: +15 pontos
- **Power-up de Vida (❤️)**: +20 pontos
- **Power-up de Pontos (💎)**: +50 pontos
