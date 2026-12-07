package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

const (
	branco = ' '
	dir    = 1  // direita
	esq    = -1 // esquerda
)

// Cores
var (
	verde    = "\033[32m"
	vermelho = "\033[31m"
	amarelo  = "\033[33m"
	magenta  = "\033[35m"
	ciano    = "\033[36m"
	normal   = "\033[0m"
)

type chave struct {
	estado string
	lido   rune
}

type acao struct {
	proximo string
	escreve rune
	move    int
}

// {estado, lido}: {próximo, escreve, movimento}
var tabela = map[chave]acao{
	// confere o formato e volta ao início
	{"q0", '1'}:    {"q0", '1', dir},
	{"q0", 'X'}:    {"q1", 'X', dir},
	{"q1", '1'}:    {"q1", '1', dir},
	{"q1", '='}:    {"q2", '=', dir},
	{"q2", '1'}:    {"q2", '1', dir},
	{"q2", branco}: {"q3", branco, esq},
	{"q3", '1'}:    {"q3", '1', esq},
	{"q3", 'X'}:    {"q3", 'X', esq},
	{"q3", '='}:    {"q3", '=', esq},
	{"q3", branco}: {"q4", branco, dir},

	// marca um 1 de a
	{"q4", '1'}: {"q5", 'A', dir},
	{"q4", 'X'}: {"q10", 'X', dir}, // acabou a
	{"q5", '1'}: {"q5", '1', dir},
	{"q5", 'X'}: {"q6", 'X', dir},

	// para cada 1 de b, risca um 1 de c
	{"q6", '1'}:  {"q7", 'Y', dir},
	{"q6", '='}:  {"q9", '=', esq}, // acabou b
	{"q7", '1'}:  {"q7", '1', dir},
	{"q7", '='}:  {"q8", '=', dir},
	{"q8", 'Z'}:  {"q8", 'Z', dir},
	{"q8", '1'}:  {"q11", 'Z', esq},
	{"q11", 'Z'}: {"q11", 'Z', esq},
	{"q11", '='}: {"q11", '=', esq},
	{"q11", '1'}: {"q11", '1', esq},
	{"q11", 'Y'}: {"q6", 'Y', dir},

	// restaura b e volta para a
	{"q9", 'Y'}:  {"q9", '1', esq},
	{"q9", 'X'}:  {"q12", 'X', esq},
	{"q12", '1'}: {"q12", '1', esq},
	{"q12", 'A'}: {"q4", 'A', dir},

	// confere se c foi todo riscado
	{"q10", '1'}:    {"q10", '1', dir},
	{"q10", '='}:    {"q13", '=', dir},
	{"q13", 'Z'}:    {"q13", 'Z', dir},
	{"q13", branco}: {"ACEITA", branco, dir},
}

func executar(palavra string, mostrar bool) (aceitou bool, passos int) {
	// pro print
	fita := append([]rune{branco}, []rune(palavra)...)
	pos := 1
	estado := "q0"

	for {
		// lidar com a fita infinita
		if pos < 0 {
			fita = append([]rune{branco}, fita...)
			pos = 0
		} else if pos == len(fita) {
			fita = append(fita, branco)
		}
		if mostrar {
			mostrarConfiguracao(passos, estado, fita, pos)
		}
		if estado == "ACEITA" {
			return true, passos
		}

		regra, existe := tabela[chave{estado, fita[pos]}]
		if !existe {
			return false, passos
		}
		fita[pos] = regra.escreve
		pos += regra.move
		estado = regra.proximo
		passos++
	}
}

// imprime o estado e a fita, com a cabeça entre colchetes
func mostrarConfiguracao(passo int, estado string, fita []rune, pos int) {
	fmt.Printf("passo %6d  %-6s  ", passo, estado)
	for i, simbolo := range fita {
		if i == pos {
			fmt.Printf(amarelo+"[%c]"+normal, simbolo)
		} else {
			fmt.Printf(cor(simbolo)+" %c "+normal, simbolo)
		}
	}
	fmt.Println()
}

func cor(simbolo rune) string {
	switch simbolo {
	case 'A':
		return ciano
	case 'Y':
		return magenta
	case 'Z':
		return verde
	}
	return normal
}

func limpar(entrada string) string {
	return strings.Join(strings.Fields(entrada), "")
}

func main() {
	mostrar := flag.Bool("passos", false, "mostra estado, fita e cabeça a cada passo")
	noColor := flag.Bool("nocolor", false, "tira as cores")
	flag.Parse()

	if *noColor {
		verde, vermelho, amarelo, magenta, ciano, normal = "", "", "", "", "", ""
	}

	entrada := strings.Join(flag.Args(), "")
	if flag.NArg() == 0 {
		fmt.Print("Palavra: ")
		entrada, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}

	aceitou, passos := executar(limpar(entrada), *mostrar)
	if aceitou {
		fmt.Printf(verde+"ACEITA"+normal+": %d passos\n", passos)
	} else {
		fmt.Printf(vermelho+"REJEITA"+normal+": %d passos\n", passos)
	}
}
