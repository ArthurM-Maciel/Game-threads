package main

import "fmt" // Para formatação de strings

// Função para interagir com elementos do ambiente
func personagemInteragir(jogo *Jogo) {
	// Mostra mensagem indicando onde o jogador está interagindo
	jogo.StatusMsg = fmt.Sprintf("Interagindo em (%d, %d)", jogo.PosX, jogo.PosY)
}

// Executa uma ação baseada no evento do teclado
func personagemExecutarAcao(ev EventoTeclado, jogo *Jogo, acoes chan<- Acao, canaisPortais map[[2]int]chan bool) bool {
	// Switch para determinar que tipo de ação executar
	switch ev.Tipo {
	case "sair":
		// Se for evento de sair, retorna false para parar o jogo
		return false

	case "interagir":
		// Chama função de interação
		personagemInteragir(jogo)
		
		// Verifica se o jogador está em cima de um portal
		if jogo.UltimoVisitado.simbolo == Portal.simbolo {
			// Cria coordenada da posição atual
			origem := [2]int{jogo.PosX, jogo.PosY}
			
			// Verifica se este portal tem um destino definido
			if destino, ok := destinosPortais[origem]; ok {
				// Envia ação de teletransporte para o destino
				acoes <- Acao{Tipo: "teleportarPersonagem", X: destino[0], Y: destino[1]}
				
				// Notifica o portal que foi usado
				if canal, existe := canaisPortais[origem]; existe {
					select {
					case canal <- true: // Tenta enviar sinal de uso
					default: // Se não conseguir enviar, ignora
					}
				}
			} else {
				// Portal sem destino definido
				jogo.StatusMsg = "Portal sem destino!"
			}
		} else {
			// Interação normal (não é portal)
			jogo.StatusMsg = fmt.Sprintf("Interagindo em (%d, %d)", jogo.PosX, jogo.PosY)
		}

	case "mover":
		// Inicializa deslocamentos como zero
		dx, dy := 0, 0
		
		// Determina direção baseada na tecla pressionada
		switch ev.Tecla {
		case 'w':
			dy = -1 // Move para cima (Y diminui)
		case 'a':
			dx = -1 // Move para esquerda (X diminui)
		case 's':
			dy = 1  // Move para baixo (Y aumenta)
		case 'd':
			dx = 1  // Move para direita (X aumenta)
		}

		// Envia ação de movimento
		acoes <- Acao{Tipo: "moverPersonagem", DX: dx, DY: dy}
		
		// Se a velocidade estiver ativa, move duas vezes
		if jogo.VelocidadeAtiva {
			acoes <- Acao{Tipo: "moverPersonagem", DX: dx, DY: dy}
		}
	}
	
	// Retorna true para continuar o jogo
	return true
}
