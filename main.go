package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const versao = "1.0.0"
const portaPadrao = 7110

const ajuda = `ARA 711 — Documentação Viva
Docs que nascem do código: cada função é uma muda, cada doc é a etiqueta.

Uso:
  ara711 demo                    ronda da estufa com as fontes de exemplo
                                 (determinística, offline)
  ara711 cobertura <pasta>       cobertura de documentação por arquivo e
                                 lista dos símbolos sem documentação
                                 (aceita também um arquivo .go/.py/.js/.ts)
  ara711 gerar <pasta> [--saida docs.md]
                                 gera a referência em Markdown (assinatura +
                                 doc de cada símbolo); sem --saida, imprime
  ara711 grafico [arquivo]       SVG de cobertura da demo
                                 (padrão: assets/grafico.svg)
  ara711 serve [porta]           estufa web em http://127.0.0.1:7110 (só local)
  ara711 --version               mostra a versão
  ara711 --help                  esta ajuda

Lê comentários // acima de func/type (Go), docstrings de def/class
(Python) e JSDoc /** */ acima de function/const/class (JS/TS).
Tudo local: nenhum código sai da sua máquina.
`

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		io.WriteString(os.Stdout, ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help", "ajuda":
		io.WriteString(os.Stdout, ajuda)
	case "versao", "version", "--version", "-v":
		fmt.Printf("ARA 711 Documentação Viva %s\n", versao)
	case "demo":
		fmt.Print(rodarDemo())
	case "cobertura":
		if len(args) < 2 {
			erroUso("cobertura precisa de uma pasta (ou arquivo): ara711 cobertura <pasta>")
		}
		r, err := AnalisarPasta(args[1])
		if err != nil {
			falhar(err)
		}
		fmt.Print(FormatarCobertura(r))
	case "gerar":
		if len(args) < 2 {
			erroUso("gerar precisa de uma pasta (ou arquivo): ara711 gerar <pasta> [--saida docs.md]")
		}
		saida := ""
		for i := 2; i < len(args); i++ {
			if (args[i] == "--saida" || args[i] == "-o") && i+1 < len(args) {
				saida = args[i+1]
				i++
			} else if strings.HasPrefix(args[i], "--saida=") {
				saida = strings.TrimPrefix(args[i], "--saida=")
			} else {
				erroUso("opção desconhecida para gerar: " + args[i])
			}
		}
		r, err := AnalisarPasta(args[1])
		if err != nil {
			falhar(err)
		}
		md := GerarMarkdown(r)
		if saida == "" {
			fmt.Print(md)
		} else {
			if dir := filepath.Dir(saida); dir != "." {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					falhar(err)
				}
			}
			if err := os.WriteFile(saida, []byte(md), 0o644); err != nil {
				falhar(err)
			}
			fmt.Printf("Referência escrita em %s (%d símbolos, cobertura %s).\n", saida, r.Total, FmtPct(r.Cobertura))
		}
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		svg := GerarGraficoSVG(RelatorioDemo())
		if dir := filepath.Dir(destino); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				falhar(err)
			}
		}
		if err := os.WriteFile(destino, []byte(svg), 0o644); err != nil {
			falhar(err)
		}
		fmt.Printf("Gráfico da estufa escrito em %s\n", destino)
	case "serve", "servir":
		porta := portaPadrao
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				erroUso("porta inválida: " + args[1])
			}
			porta = p
		}
		if err := servir(porta); err != nil {
			falhar(err)
		}
	default:
		erroUso("comando desconhecido: " + args[0])
	}
}

func erroUso(msg string) {
	fmt.Fprintln(os.Stderr, "erro:", msg)
	io.WriteString(os.Stderr, "\n"+ajuda)
	os.Exit(2)
}

func falhar(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(1)
}
