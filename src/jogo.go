package main

import (
	"bufio" // Para leitura de arquivos linha por linha
	"os"    // Para operações de arquivo
)

// Elemento representa qualquer objeto do mapa (parede, personagem, vegetação, etc)
type Elemento struct {
	simbolo  rune    // Caractere que representa o elemento na tela
	cor      Cor     // Cor do texto do elemento
	corFundo Cor     // Cor de fundo do elemento
	tangivel bool    // Indica se o elemento bloqueia passagem (true = não pode passar)
}

// Jogo contém o estado atual do jogo
type Jogo struct {
	Mapa            [][]Elemento // Matriz 2D representando o mapa do jogo
	PosX, PosY      int          // Posição atual do personagem no mapa
	UltimoVisitado  Elemento     // Elemento que estava na posição do personagem antes de mover
	StatusMsg       string       // Mensagem para exibir na barra de status
	VelocidadeAtiva bool         // Indica se o efeito de velocidade está ativo
	Pontuacao       int          // Pontuação do jogador
	Vida            int          // Vida do jogador
	Objetivos       []string     // Lista de objetivos do jogo
	InvisibilidadeAtiva bool     // Indica se o efeito de invisibilidade está ativo
	PortaisUsados   int          // Contador de portais usados
	PowerUpsColetados int        // Contador de power-ups coletados
}

// Acao representa uma ação que pode ser executada no jogo
type Acao struct {
	Tipo      string    // Tipo da ação (spawn, mover, etc.)
	X, Y      int       // Posição X e Y
	DX, DY    int       // Deslocamento X e Y (para movimentos)
	Elem      Elemento  // Elemento a ser usado na ação
	StatusMsg string    // Mensagem de status para a ação
}

// Definição de todos os elementos do jogo
var (
	Personagem      = Elemento{'☺', CorCinzaEscuro, CorPadrao, true}  // Personagem do jogador
	Inimigo         = Elemento{'☠', CorVermelho, CorPadrao, true}     // Inimigo
	Parede          = Elemento{'▤', CorParede, CorFundoParede, true}  // Parede (bloqueia passagem)
	Vegetacao       = Elemento{'♣', CorVerde, CorPadrao, false}       // Vegetação (não bloqueia)
	Vazio           = Elemento{' ', CorPadrao, CorPadrao, false}      // Espaço vazio
	Portal          = Elemento{'⚛', CorMagenta, CorPadrao, false}     // Portal de teletransporte
	PowerUpSpeed    = Elemento{'★', CorAmarelo, CorPadrao, false}     // Power-up de velocidade
	PowerUpVida     = Elemento{'♥', CorVermelho, CorPadrao, false}    // Power-up de vida
	PowerUpInvis    = Elemento{'👻', CorMagenta, CorPadrao, false}    // Power-up de invisibilidade
	PowerUpPontos   = Elemento{'💎', CorAzul, CorPadrao, false}       // Power-up de pontos
	Moeda           = Elemento{'💰', CorAmarelo, CorPadrao, false}     // Moeda para coletar
	Objetivo        = Elemento{'🎯', CorVerde, CorPadrao, false}      // Objetivo do jogo
)

// Cria uma nova instância do jogo
func jogoNovo() Jogo {
	return Jogo{
		UltimoVisitado: Vazio,
		Pontuacao:      0,
		Vida:           3,
		PortaisUsados:  0,
		PowerUpsColetados: 0,
		Objetivos: []string{
			"Colete 10 moedas (💰)",
			"Use 3 portais diferentes",
			"Colete 5 power-ups",
			"Evite inimigos por 30 segundos",
		},
	} // Inicializa com valores padrão
}

// Carrega o mapa do jogo a partir de um arquivo de texto
func jogoCarregarMapa(nome string, jogo *Jogo) error {
	// Abre o arquivo do mapa
	arq, err := os.Open(nome)
	if err != nil {
		return err // Retorna erro se não conseguir abrir o arquivo
	}
	defer arq.Close() // Garante que o arquivo seja fechado ao final

	// Cria scanner para ler o arquivo linha por linha
	scanner := bufio.NewScanner(arq)
	y := 0 // Contador de linha (coordenada Y)
	
	// Processa cada linha do arquivo
	for scanner.Scan() {
		linha := scanner.Text() // Lê a linha atual
		var linhaElems []Elemento // Cria slice para elementos da linha
		
		// Processa cada caractere da linha
		for x, ch := range linha {
			e := Vazio // Inicializa com espaço vazio
			
			// Determina que tipo de elemento é baseado no caractere
			switch ch {
			case Parede.simbolo:
				e = Parede // Caractere de parede
			case Inimigo.simbolo:
				e = Inimigo // Caractere de inimigo
			case Vegetacao.simbolo:
				e = Vegetacao // Caractere de vegetação
			case Personagem.simbolo:
				// Se encontrar o personagem, define sua posição inicial
				jogo.PosX, jogo.PosY = x, y
			}
			linhaElems = append(linhaElems, e) // Adiciona elemento à linha
		}
		jogo.Mapa = append(jogo.Mapa, linhaElems) // Adiciona linha ao mapa
		y++ // Incrementa contador de linha
	}
	
	// Verifica se houve erro durante a leitura
	if err := scanner.Err(); err != nil {
		return err
	}

	// Define o elemento que estava na posição inicial do personagem
	jogo.UltimoVisitado = jogo.Mapa[jogo.PosY][jogo.PosX]

	return nil // Retorna sucesso
}

// Verifica se o personagem pode mover para uma posição específica
func jogoPodeMoverPara(jogo *Jogo, x, y int) bool {
	// Verifica se a posição está dentro dos limites do mapa
	if y < 0 || y >= len(jogo.Mapa) {
		return false // Fora dos limites verticais
	}

	if x < 0 || x >= len(jogo.Mapa[y]) {
		return false // Fora dos limites horizontais
	}

	// Verifica se o elemento na posição é tangível (bloqueia passagem)
	if jogo.Mapa[y][x].tangivel {
		return false // Não pode passar por elementos tangíveis
	}

	return true // Pode mover para esta posição
}

// Move um elemento no mapa de uma posição para outra
func jogoMoverElemento(jogo *Jogo, x, y, dx, dy int) {
	// Calcula nova posição
	nx, ny := x+dx, y+dy

	// Salva o elemento que está sendo movido
	elemento := jogo.Mapa[y][x] 

	// Coloca o último elemento visitado na posição atual
	jogo.Mapa[y][x] = jogo.UltimoVisitado
	// Salva o elemento da nova posição como último visitado
	jogo.UltimoVisitado = jogo.Mapa[ny][nx]
	// Coloca o elemento movido na nova posição
	jogo.Mapa[ny][nx] = elemento
}
