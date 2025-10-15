# 🎮 Como Jogar o FPPD Jogo 2

## ⚠️ Problema: "device not configured"

Se você está vendo este erro, é porque o jogo precisa de um **terminal interativo real**.

## ✅ Soluções:

### 1. **Abra um Terminal Real**

- No macOS: Abra o **Terminal.app** ou **iTerm2**
- No Linux: Abra o **Terminal** ou **Konsole**
- No Windows: Use **PowerShell** ou **Command Prompt**

### 2. **Navegue até a pasta do jogo**

```bash
cd /caminho/para/fppd-jogo-2
```

### 3. **Execute o jogo**

```bash
./fppd-jogo
```

## 🎯 Alternativas se não funcionar:

### Opção A: Script de verificação

```bash
./run.sh
```

### Opção B: Execução direta com Go

```bash
go run src/*.go
```

### Opção C: Build e run

```bash
./build.sh
```

## 🚫 O que NÃO funciona:

- ❌ IDEs (VS Code, IntelliJ, etc.)
- ❌ Ambientes sem terminal interativo
- ❌ Execução em background
- ❌ Redirecionamento de entrada/saída

## ✅ O que funciona:

- ✅ Terminal real (Terminal.app, iTerm, etc.)
- ✅ SSH com terminal interativo
- ✅ Terminal integrado do sistema

## 🎮 Controles do Jogo:

- **W** - Mover para cima
- **A** - Mover para esquerda
- **S** - Mover para baixo
- **D** - Mover para direita
- **E** - Interagir com portais
- **ESC** - Sair do jogo

## 🎯 Objetivos:

1. Colete 10 moedas (💰)
2. Use 3 portais diferentes
3. Colete 5 power-ups
4. Evite inimigos por 30 segundos

Boa sorte! 🍀




