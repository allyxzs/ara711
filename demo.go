package main

import (
	"fmt"
	"strings"
)

// Fontes de exemplo embutidas (as mesmas de exemplo/): a demo é
// determinística e offline, sem depender da pasta atual nem do clone.

const fontePedidoGo = `// Package pedido guarda os pedidos da lojinha de mudas.
package pedido

import "strconv"

// Item é uma muda vendida: nome da espécie e preço em centavos.
type Item struct {
	Nome     string
	Centavos int
}

// Pedido junta os itens de uma compra e o nome de quem comprou.
type Pedido struct {
	Cliente string
	Itens   []Item
}

// NovoPedido cria um pedido vazio para o cliente informado.
func NovoPedido(cliente string) *Pedido {
	return &Pedido{Cliente: cliente}
}

// Adicionar coloca um item no pedido e devolve quantos itens há agora.
func (p *Pedido) Adicionar(item Item) int {
	p.Itens = append(p.Itens, item)
	return len(p.Itens)
}

func (p *Pedido) Total() int {
	total := 0
	for _, item := range p.Itens {
		total += item.Centavos
	}
	return total
}

func formatarMoeda(centavos int) string {
	return "R$ " + strconv.Itoa(centavos/100)
}
`

const fonteEstoquePy = `"""Estoque de mudas da estufa."""


class Estoque:
    """Prateleiras da estufa: quantas mudas de cada espécie há."""

    def __init__(self):
        """Começa com as prateleiras vazias."""
        self.mudas = {}

    def reservar(self, especie, quantidade):
        """Reserva mudas para um pedido.

        Devolve True se havia mudas suficientes; senão, não mexe
        no estoque e devolve False.
        """
        if self.mudas.get(especie, 0) < quantidade:
            return False
        self.mudas[especie] -= quantidade
        return True

    def liberar(self, especie, quantidade):
        self.mudas[especie] = self.mudas.get(especie, 0) + quantidade

    def nivel(self, especie):
        """Quantas mudas da espécie ainda estão na prateleira."""
        return self.mudas.get(especie, 0)
`

const fonteCarrinhoJS = `/**
 * Cria um carrinho vazio para a lojinha de mudas.
 * @returns {{itens: Array, cupom: string|null}} o carrinho novo
 */
export function criarCarrinho() {
  return { itens: [], cupom: null };
}

/**
 * Aplica um cupom de desconto ao carrinho.
 * @param {object} carrinho o carrinho da compra
 * @param {string} codigo o código do cupom
 */
export const aplicarCupom = (carrinho, codigo) => {
  carrinho.cupom = codigo;
  return carrinho;
};

export const fecharCompra = (carrinho) => {
  return { totalItens: carrinho.itens.length, cupom: carrinho.cupom };
};

export function limparCarrinho(carrinho) {
  carrinho.itens = [];
  carrinho.cupom = null;
}
`

// RelatorioDemo analisa as três fontes de exemplo embutidas.
func RelatorioDemo() Relatorio {
	return MontarRelatorio([]ArquivoRel{
		AnalisarFonte("exemplo/pedido.go", "go", fontePedidoGo),
		AnalisarFonte("exemplo/estoque.py", "python", fonteEstoquePy),
		AnalisarFonte("exemplo/carrinho.js", "javascript", fonteCarrinhoJS),
	})
}

// FormatarCobertura imprime o relatório em texto: cobertura por arquivo,
// geral e a lista das mudas sem etiqueta (símbolos sem documentação).
func FormatarCobertura(r Relatorio) string {
	var b strings.Builder
	for _, a := range r.Arquivos {
		fmt.Fprintf(&b, "%-24s %-10s %2d/%2d documentados  %s\n",
			a.Arquivo, a.Linguagem, a.Documentados, a.Total, FmtPct(a.Cobertura))
	}
	fmt.Fprintf(&b, "%-24s %-10s %2d/%2d documentados  %s\n",
		"TOTAL", "", r.Documentados, r.Total, FmtPct(r.Cobertura))
	sem := r.SemDocumentacao()
	if len(sem) == 0 {
		b.WriteString("\nTodas as mudas têm etiqueta: nenhum símbolo sem documentação.\n")
	} else {
		fmt.Fprintf(&b, "\nSem documentação (%d):\n", len(sem))
		for _, s := range sem {
			fmt.Fprintf(&b, "  - %s %s (%s:%d)\n", s.Tipo, s.Nome, s.Arquivo, s.Linha)
		}
	}
	return b.String()
}

func rodarDemo() string {
	r := RelatorioDemo()
	var b strings.Builder
	b.WriteString("ARA 711 — Documentação Viva · ronda da estufa (demo)\n")
	b.WriteString("Três fontes de exemplo da lojinha de mudas, analisadas na hora:\n\n")
	b.WriteString(FormatarCobertura(r))
	b.WriteString("\nEtiquetas lidas da demo (documentação que nasceu do código):\n")
	for _, a := range r.Arquivos {
		for _, s := range a.Simbolos {
			if s.Documentado {
				primeira := strings.SplitN(s.Doc, "\n", 2)[0]
				fmt.Fprintf(&b, "  %s %s — %s\n", s.Tipo, s.Nome, primeira)
			}
		}
	}
	b.WriteString("\nGere a referência completa com: ./bin/ara711 gerar exemplo --saida docs.md\n")
	return b.String()
}
