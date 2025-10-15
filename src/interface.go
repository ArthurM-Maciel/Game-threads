// interface.go - Interface gráfica do jogo usando termbox
// O código abaixo implementa a interface gráfica do jogo usando a biblioteca termbox-go.
// A biblioteca termbox-go é uma biblioteca de interface de terminal que permite desenhar
// elementos na tela, capturar eventos do teclado e gerenciar a aparência do terminal.

package main

import (
	"fmt"

	"github.com/nsf/termbox-go"
)

// Define um tipo Cor para encapsuladar as cores do termbox
type Cor = termbox.Attribute

// Definições de cores utilizadas no jogo
const (
	CorPadrao      Cor = termbox.ColorDefault
	CorCinzaEscuro     = termbox.ColorDarkGray
	CorVermelho        = termbox.ColorRed
	CorVerde           = termbox.ColorGreen
	CorParede          = termbox.ColorBlack | termbox.AttrBold | termbox.AttrDim
	CorFundoParede     = termbox.ColorDarkGray
	CorTexto           = termbox.ColorDarkGray
	CorMagenta         = termbox.ColorMagenta
	CorAmarelo         = termbox.ColorYellow
	CorAzul            = termbox.ColorBlue
	CorCiano           = termbox.ColorCyan
)

// EventoTeclado representa uma ação detectada do teclado (como mover, sair ou interagir)
type EventoTeclado struct {
	Tipo  string // "sair", "interagir", "mover"
	Tecla rune   // Tecla pressionada, usada no caso de movimento
}

// Inicializa a interface gráfica usando termbox
func interfaceIniciar() {
	if err := termbox.Init(); err != nil {
		fmt.Println("❌ Erro ao inicializar o terminal:")
		fmt.Println("   ", err)
		fmt.Println("")
		fmt.Println("💡 Soluções possíveis:")
		fmt.Println("   1. Execute o jogo em um terminal interativo")
		fmt.Println("   2. Use: go run src/*.go")
		fmt.Println("   3. Certifique-se de estar em um terminal real (não IDE)")
		fmt.Println("")
		fmt.Println("🎮 Para jogar, abra um terminal e execute:")
		fmt.Println("   ./fppd-jogo")
		panic("Terminal não interativo")
	}
}

// Encerra o uso da interface termbox
func interfaceFinalizar() {
	termbox.Close()
}

// Lê um evento do teclado e o traduz para um EventoTeclado
func interfaceLerEventoTeclado() EventoTeclado {
	ev := termbox.PollEvent()
	if ev.Type != termbox.EventKey {
		return EventoTeclado{}
	}
	if ev.Key == termbox.KeyEsc {
		return EventoTeclado{Tipo: "sair"}
	}
	if ev.Ch == 'e' {
		return EventoTeclado{Tipo: "interagir"}
	}
	return EventoTeclado{Tipo: "mover", Tecla: ev.Ch}
}

// Renderiza todo o estado atual do jogo na tela
func interfaceDesenharJogo(jogo *Jogo) {
	interfaceLimparTela()

	// Desenha todos os elementos do mapa
	for y, linha := range jogo.Mapa {
		for x, elem := range linha {
			interfaceDesenharElemento(x, y, elem)
		}
	}

	// Desenha o personagem sobre o mapa
	interfaceDesenharElemento(jogo.PosX, jogo.PosY, Personagem)

	// Desenha a barra de status
	interfaceDesenharBarraDeStatus(jogo)

	// Força a atualização do terminal
	interfaceAtualizarTela()
}

// Limpa a tela do terminal
func interfaceLimparTela() {
	termbox.Clear(CorPadrao, CorPadrao)
}

// Força a atualização da tela do terminal com os dados desenhados
func interfaceAtualizarTela() {
	termbox.Flush()
}

// Desenha um elemento na posição (x, y)
func interfaceDesenharElemento(x, y int, elem Elemento) {
	termbox.SetCell(x, y, elem.simbolo, elem.cor, elem.corFundo)
}

func interfaceDesenharBarraDeStatus(jogo *Jogo) {
	// Linha 1: Status principal
	statusMsg := jogo.StatusMsg
	if jogo.VelocidadeAtiva {
		statusMsg = "⚡VELOCIDADE ATIVA! " + statusMsg
	}
	if jogo.InvisibilidadeAtiva {
		statusMsg = "👻INVISÍVEL! " + statusMsg
	}

	for i, c := range statusMsg {
		cor := CorTexto
		if jogo.VelocidadeAtiva && i < 20 { // Destaca o indicador de velocidade
			cor = CorVerde
		} else if jogo.InvisibilidadeAtiva && i < 12 {
			cor = CorMagenta
		}
		termbox.SetCell(i, len(jogo.Mapa)+1, c, cor, CorPadrao)
	}

	// Linha 2: Informações do jogador
	infoJogador := fmt.Sprintf("Vida: %d ❤️  Pontos: %d 💰", jogo.Vida, jogo.Pontuacao)
	for i, c := range infoJogador {
		cor := CorTexto
		if i < 6 { // Destaca "Vida:"
			cor = CorVermelho
		} else if i > 6 && i < 15 { // Destaca os pontos
			cor = CorAmarelo
		}
		termbox.SetCell(i, len(jogo.Mapa)+2, c, cor, CorPadrao)
	}

	// Linha 3: Objetivos
	if len(jogo.Objetivos) > 0 {
		objetivoAtual := "Objetivo: " + jogo.Objetivos[0]
		for i, c := range objetivoAtual {
			cor := CorCiano
			if i < 9 { // Destaca "Objetivo:"
				cor = CorVerde
			}
			termbox.SetCell(i, len(jogo.Mapa)+3, c, cor, CorPadrao)
		}
	}

	// Linha 4: Instruções
	msg := "Use WASD para mover, E para interagir, ESC para sair"
	for i, c := range msg {
		termbox.SetCell(i, len(jogo.Mapa)+4, c, CorTexto, CorPadrao)
	}
}
