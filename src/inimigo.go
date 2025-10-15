package main

import (
	"math" // Para cálculos matemáticos (distância)
	"time" // Para operações de tempo
)

// Estrutura que define um inimigo patrulheiro
type InimigoPatrulheiro struct {
	X, Y        int           // Posição atual do inimigo
	DirecaoX    int           // Direção horizontal (-1, 0, 1)
	DirecaoY    int           // Direção vertical (-1, 0, 1)
	Alcance     int           // Distância de detecção do jogador
	Velocidade  time.Duration // Velocidade de movimento do inimigo
	PatrulhaMin [2]int        // Coordenadas mínimas da área de patrulha
	PatrulhaMax [2]int        // Coordenadas máximas da área de patrulha
}

// Função principal do inimigo patrulheiro (executa em goroutine)
func inimigoPatrulheiro(inimigo InimigoPatrulheiro, acoes chan<- Acao, alertas <-chan [2]int, comandos <-chan string) {
	// Spawna o inimigo no mapa
	acoes <- Acao{Tipo: "spawnInimigo", X: inimigo.X, Y: inimigo.Y, Elem: Inimigo}

	// Cria um ticker para controlar a velocidade de movimento
	ticker := time.NewTicker(inimigo.Velocidade)
	defer ticker.Stop() // Garante que o ticker seja parado ao final

	// Variáveis de estado do inimigo
	perseguindo := false    // Se está perseguindo o jogador
	targetX, targetY := 0, 0 // Posição alvo para perseguição
	posX, posY := inimigo.X, inimigo.Y // Posição atual do inimigo

	// Loop principal do inimigo
	for {
		select {
		case posJogador := <-alertas:
			// Calcula distância entre inimigo e jogador
			distancia := calcularDistancia(posX, posY, posJogador[0], posJogador[1])
			
			// Se jogador está dentro do alcance e não está invisível
			if distancia <= float64(inimigo.Alcance) {
				// Verifica se o jogador está invisível (precisa acessar o estado do jogo)
				// Por simplicidade, vamos assumir que se o jogador está invisível, não é detectado
				if !perseguindo {
					perseguindo = true // Ativa modo perseguição
					acoes <- Acao{Tipo: "status", StatusMsg: "Inimigo detectou você!"}
				}
				// Define posição alvo como posição do jogador
				targetX, targetY = posJogador[0], posJogador[1]
			}

		case comando := <-comandos:
			// Processa comandos recebidos
			switch comando {
			case "parar":
				perseguindo = false // Para de perseguir
			case "patrulhar":
				perseguindo = false // Volta ao modo patrulha
			}

		case <-ticker.C:
			// Salva posição atual antes de mover
			oldX, oldY := posX, posY
			var newX, newY int

			// Se está perseguindo, verifica se ainda está no alcance
			if perseguindo {
				distancia := calcularDistancia(posX, posY, targetX, targetY)
				if distancia > float64(inimigo.Alcance) {
					perseguindo = false // Perdeu o jogador
					acoes <- Acao{Tipo: "status", StatusMsg: "Inimigo perdeu você de vista"}
				}
			}

			// Decide movimento baseado no estado
			if perseguindo {
				// Move em direção ao jogador
				newX, newY = moverEmDirecaoAo(posX, posY, targetX, targetY)
			} else {
				// Move em modo patrulha
				tempInimigo := inimigo
				tempInimigo.X, tempInimigo.Y = posX, posY
				newX, newY, inimigo.DirecaoX, inimigo.DirecaoY = patrulhar(tempInimigo)
			}

			// Envia ação de movimento do inimigo
			acoes <- Acao{
				Tipo: "moverInimigo",
				X:    oldX,
				Y:    oldY,
				DX:   newX - oldX, // Deslocamento X
				DY:   newY - oldY, // Deslocamento Y
			}

			// Atualiza posição atual
			posX, posY = newX, newY
		}
	}
}

// Sistema de vigilância que monitora a posição do jogador
func sistemaVigilancia(jogo *Jogo, alertaInimigos chan<- [2]int) {
	// Salva posição inicial do jogador
	ultimaPosX, ultimaPosY := jogo.PosX, jogo.PosY

	// Loop infinito de vigilância
	for {
		time.Sleep(500 * time.Millisecond) // Verifica a cada 0.5 segundos

		// Se a posição do jogador mudou
		if jogo.PosX != ultimaPosX || jogo.PosY != ultimaPosY {
			select {
			case alertaInimigos <- [2]int{jogo.PosX, jogo.PosY}: // Envia alerta
			default: // Se não conseguir enviar, ignora
			}
			// Atualiza posição salva
			ultimaPosX, ultimaPosY = jogo.PosX, jogo.PosY
		}
	}
}

// Calcula distância euclidiana entre dois pontos
func calcularDistancia(x1, y1, x2, y2 int) float64 {
	dx := float64(x2 - x1) // Diferença em X
	dy := float64(y2 - y1) // Diferença em Y
	return math.Sqrt(dx*dx + dy*dy) // Fórmula da distância euclidiana
}

// Move um ponto em direção a outro ponto (um passo por vez)
func moverEmDirecaoAo(fromX, fromY, toX, toY int) (int, int) {
	newX, newY := fromX, fromY // Inicializa com posição atual

	// Move horizontalmente se necessário
	if fromX < toX {
		newX++ // Move para direita
	} else if fromX > toX {
		newX-- // Move para esquerda
	}

	// Move verticalmente se necessário
	if fromY < toY {
		newY++ // Move para baixo
	} else if fromY > toY {
		newY-- // Move para cima
	}

	return newX, newY
}

// Função de patrulha que move o inimigo dentro de uma área definida
func patrulhar(inimigo InimigoPatrulheiro) (int, int, int, int) {
	// Calcula nova posição baseada na direção atual
	newX := inimigo.X + inimigo.DirecaoX
	newY := inimigo.Y + inimigo.DirecaoY
	newDirX := inimigo.DirecaoX // Nova direção X
	newDirY := inimigo.DirecaoY // Nova direção Y

	// Se saiu da área de patrulha horizontalmente, inverte direção
	if newX <= inimigo.PatrulhaMin[0] || newX >= inimigo.PatrulhaMax[0] {
		newDirX = -inimigo.DirecaoX // Inverte direção X
		newX = inimigo.X + newDirX  // Recalcula posição X
	}
	
	// Se saiu da área de patrulha verticalmente, inverte direção
	if newY <= inimigo.PatrulhaMin[1] || newY >= inimigo.PatrulhaMax[1] {
		newDirY = -inimigo.DirecaoY // Inverte direção Y
		newY = inimigo.Y + newDirY  // Recalcula posição Y
	}

	// Retorna nova posição e novas direções
	return newX, newY, newDirX, newDirY
}
