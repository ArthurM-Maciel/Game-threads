// main.go - Loop principal do jogo com gerenciador concorrente
package main

import (
	"os"   // Para acessar argumentos da linha de comando
	"time" // Para operações de tempo e delays
)

// gerenciadorJogo é uma goroutine que processa todas as ações do jogo
// Recebe ações através do canal 'acoes' e atualiza o estado do jogo
func gerenciadorJogo(jogo *Jogo, acoes <-chan Acao) {
	// Loop infinito que processa cada ação recebida
	for acao := range acoes {
		// Switch para determinar que tipo de ação executar
		switch acao.Tipo {
		case "spawn":
			// Coloca um elemento no mapa na posição especificada
			jogo.Mapa[acao.Y][acao.X] = acao.Elem

		case "spawnInimigo":
			// Spawna inimigo apenas se a posição estiver vazia
			if jogo.Mapa[acao.Y][acao.X].simbolo == ' ' {
				jogo.Mapa[acao.Y][acao.X] = acao.Elem
			}

		case "status":
			// Atualiza a mensagem de status do jogo
			if acao.StatusMsg != "" {
				jogo.StatusMsg = acao.StatusMsg
			} else {
				jogo.StatusMsg = "Você entrou no portal!"
			}

		case "moverPersonagem":
			// Calcula nova posição do personagem
			nx, ny := jogo.PosX+acao.DX, jogo.PosY+acao.DY
			// Verifica se pode mover para a nova posição
			if jogoPodeMoverPara(jogo, nx, ny) {

				// Verifica se há power-ups na nova posição
				switch jogo.Mapa[ny][nx].simbolo {
				case PowerUpSpeed.simbolo:
					// Remove o power-up do mapa
					jogo.Mapa[ny][nx] = Vazio
					// Ativa o efeito de velocidade
					jogo.VelocidadeAtiva = true
					jogo.Pontuacao += 10
					jogo.PowerUpsColetados++
					jogo.StatusMsg = "VELOCIDADE ATIVADA! Move 2x mais rápido por 8 segundos!"

					// Cria uma goroutine para desativar a velocidade após 8 segundos
					go func(g *Jogo) {
						time.Sleep(8 * time.Second)  // Espera 8 segundos
						g.VelocidadeAtiva = false   // Desativa a velocidade
						g.StatusMsg = "Efeito de velocidade terminou."
					}(jogo)

				case PowerUpVida.simbolo:
					// Remove o power-up do mapa
					jogo.Mapa[ny][nx] = Vazio
					// Adiciona vida
					jogo.Vida++
					jogo.Pontuacao += 20
					jogo.PowerUpsColetados++
					jogo.StatusMsg = "Vida restaurada! +1 ❤️"

				case PowerUpInvis.simbolo:
					// Remove o power-up do mapa
					jogo.Mapa[ny][nx] = Vazio
					// Ativa o efeito de invisibilidade
					jogo.InvisibilidadeAtiva = true
					jogo.Pontuacao += 15
					jogo.PowerUpsColetados++
					jogo.StatusMsg = "INVISIBILIDADE ATIVADA! Inimigos não te veem por 10 segundos!"

					// Cria uma goroutine para desativar a invisibilidade após 10 segundos
					go func(g *Jogo) {
						time.Sleep(10 * time.Second)  // Espera 10 segundos
						g.InvisibilidadeAtiva = false // Desativa a invisibilidade
						g.StatusMsg = "Efeito de invisibilidade terminou."
					}(jogo)

				case PowerUpPontos.simbolo:
					// Remove o power-up do mapa
					jogo.Mapa[ny][nx] = Vazio
					// Adiciona pontos extras
					jogo.Pontuacao += 50
					jogo.PowerUpsColetados++
					jogo.StatusMsg = "Power-up de pontos coletado! +50 💎"

				case Moeda.simbolo:
					// Remove a moeda do mapa
					jogo.Mapa[ny][nx] = Vazio
					// Adiciona pontos
					jogo.Pontuacao += 5
					jogo.StatusMsg = "Moeda coletada! +5 💰"
					
					// Verifica se completou objetivo de moedas
					if jogo.Pontuacao >= 50 && len(jogo.Objetivos) > 0 && jogo.Objetivos[0] == "Colete 10 moedas (💰)" {
						jogo.Objetivos = jogo.Objetivos[1:] // Remove primeiro objetivo
						jogo.StatusMsg = "Objetivo completado! Colete 10 moedas ✅"
					}
				}

				// Verifica se há colisão com inimigo
				if jogo.Mapa[ny][nx].simbolo == Inimigo.simbolo && !jogo.InvisibilidadeAtiva {
					// Colisão com inimigo - perde vida
					jogo.Vida--
					jogo.StatusMsg = "Você foi atingido por um inimigo! -1 ❤️"
					
					// Verifica se o jogo acabou
					if jogo.Vida <= 0 {
						jogo.StatusMsg = "GAME OVER! Você perdeu todas as vidas!"
						// Aqui você poderia adicionar lógica para reiniciar o jogo
					}
				} else {
					// Move o personagem no mapa
					jogoMoverElemento(jogo, jogo.PosX, jogo.PosY, acao.DX, acao.DY)
					// Atualiza a posição do personagem
					jogo.PosX, jogo.PosY = nx, ny
				}
			}

		case "moverInimigo":
			// Calcula nova posição do inimigo
			nx, ny := acao.X+acao.DX, acao.Y+acao.DY

			// Verifica se a nova posição está dentro dos limites do mapa
			if nx >= 0 && ny >= 0 && ny < len(jogo.Mapa) && nx < len(jogo.Mapa[ny]) {
				// Verifica se a posição não é tangível e não tem outro inimigo
				if !jogo.Mapa[ny][nx].tangivel && jogo.Mapa[ny][nx].simbolo != Inimigo.simbolo {
					// Verifica se realmente há um inimigo na posição atual
					if jogo.Mapa[acao.Y][acao.X].simbolo == Inimigo.simbolo {
						// Remove inimigo da posição atual
						jogo.Mapa[acao.Y][acao.X] = Vazio
						// Coloca inimigo na nova posição
						jogo.Mapa[ny][nx] = Inimigo
					}
				}
			}

		case "teleportarPersonagem":
			// Restaura o elemento que estava na posição do personagem
			jogo.Mapa[jogo.PosY][jogo.PosX] = jogo.UltimoVisitado

			// Move o personagem para a nova posição
			jogo.PosX, jogo.PosY = acao.X, acao.Y

			// Salva o elemento da nova posição e coloca o personagem lá
			jogo.UltimoVisitado = jogo.Mapa[jogo.PosY][jogo.PosX]
			jogo.Mapa[jogo.PosY][jogo.PosX] = Personagem

			jogo.PortaisUsados++
			jogo.StatusMsg = "Você usou o portal!"

		case "ativarVelocidade":
			// Ativa o efeito de velocidade
			jogo.VelocidadeAtiva = true
			if acao.StatusMsg != "" {
				jogo.StatusMsg = acao.StatusMsg
			}

		case "desativarVelocidade":
			// Desativa o efeito de velocidade
			jogo.VelocidadeAtiva = false
			if acao.StatusMsg != "" {
				jogo.StatusMsg = acao.StatusMsg
			}

		}

		// Redesenha a interface após cada ação
		interfaceDesenharJogo(jogo)
	}
}

// Função principal do programa
func main() {
	// Inicializa a interface gráfica (termbox)
	interfaceIniciar()
	// Garante que a interface seja finalizada quando o programa terminar
	defer interfaceFinalizar()

	// Define o arquivo de mapa padrão
	mapaFile := "src/mapa.txt"
	// Se houver argumentos na linha de comando, usa o primeiro como arquivo de mapa
	if len(os.Args) > 1 {
		mapaFile = os.Args[1]
	}

	// Cria uma nova instância do jogo
	jogo := jogoNovo()
	// Carrega o mapa do arquivo especificado
	if err := jogoCarregarMapa(mapaFile, &jogo); err != nil {
		panic(err) // Para o programa se não conseguir carregar o mapa
	}

	// Cria canal para comunicação entre componentes do jogo
	acoes := make(chan Acao)
	// Inicia o gerenciador do jogo em uma goroutine separada
	go gerenciadorJogo(&jogo, acoes)

	// Cria canais para comunicação com inimigos
	alertaInimigos := make(chan [2]int, 10)  // Canal para alertas de posição do jogador
	comandosInimigo1 := make(chan string, 5) // Canal para comandos aos inimigos

	// Cria mapa de canais para uso dos portais
	canaisUsoPortal := make(map[[2]int] chan bool)
	// Portal 1 em (11,3)
	portal1Usado := make(chan bool, 1)
	canaisUsoPortal[[2]int{11,3}] = portal1Usado
	go portal(11, 3, acoes, portal1Usado)

	// Portal 2 em (43,3)
	portal2Usado := make(chan bool, 1)
	canaisUsoPortal[[2]int{43, 3}] = portal2Usado
	go portal(43, 3, acoes, portal2Usado)

	// Desenha o estado inicial do jogo
	interfaceDesenharJogo(&jogo)

	// Configura o inimigo patrulheiro
	inimigo1 := InimigoPatrulheiro{
		X: 43, Y: 14,           // Posição inicial
		DirecaoX: 1, DirecaoY: 0, // Direção inicial (direita)
		Alcance:     5,         // Distância de detecção
		Velocidade:  1 * time.Second, // Velocidade de movimento
		PatrulhaMin: [2]int{10, 8},   // Área mínima de patrulha
		PatrulhaMax: [2]int{25, 15},  // Área máxima de patrulha
	}
	// Inicia o inimigo em uma goroutine separada
	go inimigoPatrulheiro(inimigo1, acoes, alertaInimigos, comandosInimigo1)
	// Inicia o sistema de vigilância em uma goroutine separada
	go sistemaVigilancia(&jogo, alertaInimigos)

	// Inicia o gerenciador de power-ups em uma goroutine separada
	go gerenciadorPowerUpsSimples(acoes, &jogo)

	// Loop principal do jogo
	for {
		// Lê evento do teclado
		evento := interfaceLerEventoTeclado()
		// Executa a ação do personagem e verifica se deve continuar
		if continuar := personagemExecutarAcao(evento, &jogo, acoes, canaisUsoPortal); !continuar {
			break // Sai do loop se o jogador quiser sair
		}
	}

}
