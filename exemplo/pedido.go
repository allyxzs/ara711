// Package pedido guarda os pedidos da lojinha de mudas.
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
