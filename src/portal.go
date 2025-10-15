package main

import (
	"time" // Para operações de tempo
)

// Função que gerencia um portal específico (executa em goroutine)
func portal(x, y int, acoes chan<- Acao, usado <-chan bool) {
	// Loop infinito do portal
	for {
		// Spawna o portal no mapa
		acoes <- Acao{Tipo: "spawn", X: x, Y: y, Elem: Portal}

		// Cria timeout de 10 segundos para o portal ficar aberto
		timeout := time.After(10 * time.Second)
		aberto := true // Flag para controlar se o portal está aberto

		// Loop enquanto o portal está aberto
		for aberto {
			select {
			case <-usado:
				// Portal foi usado, mostra mensagem de sucesso
				acoes <- Acao{Tipo: "status", StatusMsg: "Você atravessou o portal a tempo!"}
			case <-timeout:
				// Timeout atingido, portal se fecha
				aberto = false
				acoes <- Acao{Tipo: "status", StatusMsg: "O portal se fechou!"}
			}
		}

		// Remove o portal do mapa
		acoes <- Acao{Tipo: "spawn", X: x, Y: y, Elem: Vazio}
		
		// Espera 5 segundos antes de reaparecer
		time.Sleep(5 * time.Second)
	}
}

// Mapa que define os destinos dos portais
var destinosPortais = map[[2]int][2]int{
	{11, 3}: {43, 3}, // Portal em (11,3) leva para (43,3)
	{43, 3}: {11, 3}, // Portal em (43,3) leva para (11,3)
}
