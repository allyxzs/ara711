package main

import (
	"fmt"
	"html"
	"strings"
)

// GerarGraficoSVG desenha a cobertura por arquivo como canteiros da estufa:
// cada arquivo é uma fileira, a parte verde é o que tem etiqueta (doc) e a
// parte de terra é o que ainda espera documentação. Determinístico byte a byte.
func GerarGraficoSVG(r Relatorio) string {
	const largura = 820
	altura := 150 + len(r.Arquivos)*64 + 56
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Cobertura de documentação por arquivo">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<rect width="820" height="100%" fill="#eaf4e6"/>` + "\n")
	// vidros da estufa
	for x := 20; x < 820; x += 100 {
		fmt.Fprintf(&b, `<line x1="%d" y1="0" x2="%d" y2="%d" stroke="#bcd8c0" stroke-width="2"/>`+"\n", x, x, altura)
	}
	b.WriteString(`<text x="36" y="46" font-family="Georgia, serif" font-size="26" fill="#1e4620">Estufa da documentação — cobertura por arquivo</text>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="74" font-family="Georgia, serif" font-size="16" fill="#3c5a3a">%d de %d símbolos com etiqueta · cobertura geral %s · %d sem documentação</text>`+"\n",
		r.Documentados, r.Total, FmtPct(r.Cobertura), r.SemDoc)
	y := 104
	for _, a := range r.Arquivos {
		larguraBarra := 560.0
		verde := larguraBarra * a.Cobertura / 100
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="monospace" font-size="15" fill="#1e4620">%s</text>`+"\n", y+16, html.EscapeString(a.Arquivo))
		fmt.Fprintf(&b, `<text x="700" y="%d" font-family="Georgia, serif" font-size="15" fill="#1e4620">%d/%d · %s</text>`+"\n", y+16, a.Documentados, a.Total, FmtPct(a.Cobertura))
		// canteiro: terra ao fundo, verde por cima
		fmt.Fprintf(&b, `<rect x="36" y="%d" width="%.0f" height="22" rx="6" fill="#8a5a33"/>`+"\n", y+24, larguraBarra)
		if verde > 0 {
			fmt.Fprintf(&b, `<rect x="36" y="%d" width="%.1f" height="22" rx="6" fill="#2e7d32"/>`+"\n", y+24, verde)
		}
		// mudinhas ao longo do canteiro: uma por símbolo
		if a.Total > 0 {
			for i, s := range a.Simbolos {
				cx := 36 + larguraBarra*(float64(i)+0.5)/float64(a.Total)
				cor := "#c9a86a" // broto pálido, sem etiqueta
				alturaMuda := 10.0
				if s.Documentado {
					cor = "#43a047"
					alturaMuda = 20
				}
				fmt.Fprintf(&b, `<line x1="%.1f" y1="%d" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="3"/>`+"\n", cx, y+24, cx, float64(y+24)-alturaMuda, cor)
				fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="5" fill="%s"/>`+"\n", cx, float64(y+24)-alturaMuda, cor)
			}
		}
		y += 64
	}
	fmt.Fprintf(&b, `<text x="36" y="%d" font-family="Georgia, serif" font-size="14" fill="#3c5a3a">Verde = documentado · terra = esperando etiqueta · gerado pelo próprio ARA 711 (comando grafico)</text>`+"\n", y+22)
	b.WriteString("</svg>\n")
	return b.String()
}
