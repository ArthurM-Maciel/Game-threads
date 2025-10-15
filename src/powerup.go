package main

import (
	"time" // Para operações de tempo
)

// Estrutura que define um power-up
type PowerUp struct {
	X, Y    int           // Posição do power-up
	Tipo    string        // Tipo do power-up
	Ativo   bool          // Se está ativo
	Duracao time.Duration // Duração do efeito
}

// Estrutura para sistema de velocidade
type SistemaVelocidade struct {
	VelocidadeAtiva bool          // Se a velocidade está ativa
	TempoRestante   time.Duration // Tempo restante do efeito
}

// Referência para o power-up de velocidade
var PowerUpVelocidade = PowerUpSpeed

// Posições fixas onde os power-ups podem aparecer
var posicoesPowerUp = [][2]int{
	{15, 8},  // Posição 1
	{35, 12}, // Posição 2
	{20, 20}, // Posição 3
	{50, 15}, // Posição 4
	{25, 5},  // Posição 5
	{40, 18}, // Posição 6
	{10, 15}, // Posição 7
	{45, 8},  // Posição 8
}

// Gerenciador principal dos power-ups (executa em goroutine)
func gerenciadorPowerUpsSimples(acoes chan<- Acao, jogo *Jogo) {
	posicaoAtual := 0 // Índice da posição atual
	contadorMoedas := 0 // Contador para spawnar moedas

	// Loop infinito do gerenciador
	for {
		time.Sleep(8 * time.Second) // Espera 8 segundos entre spawns

		// Pega a posição atual do array de posições
		x, y := posicoesPowerUp[posicaoAtual][0], posicoesPowerUp[posicaoAtual][1]

		// Verifica se a posição é válida e não tem obstáculo
		if y < len(jogo.Mapa) && x < len(jogo.Mapa[y]) && !jogo.Mapa[y][x].tangivel {
			// Escolhe tipo de power-up baseado no contador
			var elemento Elemento
			var mensagem string
			
			switch contadorMoedas % 5 {
			case 0:
				elemento = PowerUpSpeed
				mensagem = "Power-up de velocidade apareceu!"
			case 1:
				elemento = PowerUpVida
				mensagem = "Power-up de vida apareceu!"
			case 2:
				elemento = PowerUpInvis
				mensagem = "Power-up de invisibilidade apareceu!"
			case 3:
				elemento = PowerUpPontos
				mensagem = "Power-up de pontos apareceu!"
			case 4:
				elemento = Moeda
				mensagem = "Moeda apareceu!"
			}

			// Spawna o power-up
			acoes <- Acao{Tipo: "spawn", X: x, Y: y, Elem: elemento}
			acoes <- Acao{Tipo: "status", StatusMsg: mensagem}

			// Cria goroutine para remover o power-up após 15 segundos
			go func(px, py int, elem Elemento) {
				time.Sleep(15 * time.Second) // Espera 15 segundos
				
				// Se o power-up ainda estiver lá, remove
				if jogo.Mapa[py][px].simbolo == elem.simbolo {
					acoes <- Acao{Tipo: "spawn", X: px, Y: py, Elem: Vazio}
					acoes <- Acao{Tipo: "status", StatusMsg: "Item desapareceu..."}
				}
			}(x, y, elemento) // Passa as coordenadas e elemento para a goroutine
		}
		
		// Avança para a próxima posição (volta ao início se necessário)
		posicaoAtual = (posicaoAtual + 1) % len(posicoesPowerUp)
		contadorMoedas++
	}
}
