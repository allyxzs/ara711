package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func buscar(t *testing.T, rel ArquivoRel, nome string) Simbolo {
	t.Helper()
	for _, s := range rel.Simbolos {
		if s.Nome == nome {
			return s
		}
	}
	t.Fatalf("símbolo %q não encontrado em %v", nome, rel.Simbolos)
	return Simbolo{}
}

func TestExtrairGo(t *testing.T) {
	fonte := `// Package x faz coisas.
package x

// Soma devolve a soma de a e b.
func Soma(a, b int) int { return a + b }

func subtrai(a, b int) int { return a - b }

// Caixa guarda um valor.
type Caixa struct{ V int }

// Abrir devolve o valor guardado.
func (c Caixa) Abrir() int { return c.V }

type (
	// Par é um par de números.
	Par struct{ A, B int }
	Solto struct{ X int }
)
`
	rel := AnalisarFonte("x.go", "go", fonte)
	if rel.Total != 6 {
		t.Fatalf("total = %d, esperado 6: %+v", rel.Total, rel.Simbolos)
	}
	if s := buscar(t, rel, "Soma"); !s.Documentado || !strings.Contains(s.Doc, "soma de a e b") || s.Tipo != "função" || !s.Exportado {
		t.Errorf("Soma inesperado: %+v", s)
	}
	if s := buscar(t, rel, "subtrai"); s.Documentado || s.Exportado {
		t.Errorf("subtrai devia estar sem doc e não exportado: %+v", s)
	}
	if s := buscar(t, rel, "Abrir"); s.Tipo != "método" || !s.Documentado {
		t.Errorf("Abrir inesperado: %+v", s)
	}
	if s := buscar(t, rel, "Par"); !s.Documentado {
		t.Errorf("Par (bloco type) devia ter doc: %+v", s)
	}
	if s := buscar(t, rel, "Solto"); s.Documentado {
		t.Errorf("Solto não devia herdar a doc do Par: %+v", s)
	}
	if rel.Documentados != 4 {
		t.Errorf("documentados = %d, esperado 4", rel.Documentados)
	}
}

func TestExtrairPython(t *testing.T) {
	fonte := `"""Módulo de exemplo."""


class Muda:
    """Uma muda da estufa."""

    def regar(self, ml):
        """Rega a muda com ml mililitros."""
        return ml

    def podar(self):
        return None


def plantar(especie):
    # comentário comum não é docstring
    return especie


async def colher(especie):
    """Colhe a espécie quando madura."""
    return especie
`
	rel := AnalisarFonte("muda.py", "python", fonte)
	if rel.Total != 5 {
		t.Fatalf("total = %d, esperado 5: %+v", rel.Total, rel.Simbolos)
	}
	if s := buscar(t, rel, "Muda"); s.Tipo != "classe" || !s.Documentado {
		t.Errorf("Muda inesperado: %+v", s)
	}
	if s := buscar(t, rel, "regar"); s.Tipo != "método" || !strings.Contains(s.Doc, "mililitros") {
		t.Errorf("regar inesperado: %+v", s)
	}
	if s := buscar(t, rel, "podar"); s.Documentado {
		t.Errorf("podar devia estar sem doc: %+v", s)
	}
	if s := buscar(t, rel, "plantar"); s.Documentado {
		t.Errorf("comentário # não conta como docstring: %+v", s)
	}
	if s := buscar(t, rel, "colher"); !s.Documentado {
		t.Errorf("colher (async def) devia ter doc: %+v", s)
	}
}

func TestExtrairJS(t *testing.T) {
	fonte := `/**
 * Soma dois números.
 * @param {number} a primeiro
 */
export function soma(a, b) { return a + b; }

/** Dobra o valor. */
export const dobra = (n) => n * 2;

export const triplica = (n) => n * 3;

function segredo() { return 42; }

/** Um vaso da estufa. */
export class Vaso {}

/** Formato de uma etiqueta. */
export interface Etiqueta { nome: string }
`
	rel := AnalisarFonte("vaso.ts", "typescript", fonte)
	if rel.Total != 6 {
		t.Fatalf("total = %d, esperado 6: %+v", rel.Total, rel.Simbolos)
	}
	if s := buscar(t, rel, "soma"); !s.Documentado || !strings.Contains(s.Doc, "Soma dois") {
		t.Errorf("soma inesperado: %+v", s)
	}
	if s := buscar(t, rel, "dobra"); !s.Documentado || !strings.Contains(s.Assinatura, "=>") {
		t.Errorf("dobra inesperado: %+v", s)
	}
	if s := buscar(t, rel, "triplica"); s.Documentado {
		t.Errorf("triplica devia estar sem doc: %+v", s)
	}
	if s := buscar(t, rel, "Vaso"); s.Tipo != "classe" || !s.Documentado {
		t.Errorf("Vaso inesperado: %+v", s)
	}
	if s := buscar(t, rel, "Etiqueta"); s.Tipo != "interface" || !s.Documentado {
		t.Errorf("Etiqueta inesperado: %+v", s)
	}
	if rel.Documentados != 4 {
		t.Errorf("documentados = %d, esperado 4", rel.Documentados)
	}
}

func TestCoberturaEMarkdown(t *testing.T) {
	r := RelatorioDemo()
	if r.Total != 15 || r.Documentados != 10 || r.SemDoc != 5 {
		t.Fatalf("demo: total=%d doc=%d sem=%d, esperado 15/10/5", r.Total, r.Documentados, r.SemDoc)
	}
	if got := FmtPct(r.Cobertura); got != "66,7%" {
		t.Errorf("cobertura da demo = %s, esperado 66,7%%", got)
	}
	esperado := map[string]string{
		"exemplo/pedido.go":   "66,7%",
		"exemplo/estoque.py":  "80,0%",
		"exemplo/carrinho.js": "50,0%",
	}
	for _, a := range r.Arquivos {
		if FmtPct(a.Cobertura) != esperado[a.Arquivo] {
			t.Errorf("%s cobertura %s, esperado %s", a.Arquivo, FmtPct(a.Cobertura), esperado[a.Arquivo])
		}
	}
	md := GerarMarkdown(r)
	for _, trecho := range []string{
		"# Referência gerada pelo ARA 711",
		"### função `NovoPedido`",
		"func NovoPedido(cliente string) *Pedido",
		"NovoPedido cria um pedido vazio",
		"_Sem documentação._",
		"### método `Total`",
		"### classe `Estoque`",
		"export const aplicarCupom",
	} {
		if !strings.Contains(md, trecho) {
			t.Errorf("markdown sem o trecho %q", trecho)
		}
	}
	sem := r.SemDocumentacao()
	nomes := []string{}
	for _, s := range sem {
		nomes = append(nomes, s.Nome)
	}
	quer := "Total,formatarMoeda,liberar,fecharCompra,limparCarrinho"
	if strings.Join(nomes, ",") != quer {
		t.Errorf("sem doc = %v, esperado %s", nomes, quer)
	}
}

func TestAnalisarPasta(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a\n\n// Um devolve 1.\nfunc Um() int { return 1 }\n\nfunc dois() int { return 2 }\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "a_test.go"), []byte("package a\n\nfunc TestUm() {}\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "sub", "b.py"), []byte("def tres():\n    \"\"\"Devolve 3.\"\"\"\n    return 3\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "leiame.txt"), []byte("func Ignorado() {}\n"), 0o644)

	r, err := AnalisarPasta(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Arquivos) != 2 || r.Total != 3 || r.Documentados != 2 {
		t.Fatalf("relatório inesperado: %+v", r)
	}
	if r.Arquivos[1].Arquivo != "sub/b.py" {
		t.Errorf("caminho relativo inesperado: %s", r.Arquivos[1].Arquivo)
	}
	if _, err := AnalisarPasta(filepath.Join(dir, "nao-existe")); err == nil {
		t.Error("pasta inexistente devia dar erro")
	}
}

func TestDemoDeterministica(t *testing.T) {
	a, b := rodarDemo(), rodarDemo()
	if a != b {
		t.Error("demo não é determinística")
	}
	for _, trecho := range []string{"15", "10/15", "66,7%", "Sem documentação (5):", "Total"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("demo sem o trecho %q:\n%s", trecho, a)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a := GerarGraficoSVG(RelatorioDemo())
	b := GerarGraficoSVG(RelatorioDemo())
	if a != b {
		t.Error("grafico não é determinístico byte a byte")
	}
	for _, trecho := range []string{"<svg", "exemplo/pedido.go", "66,7%", "80,0%", "50,0%"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("grafico sem o trecho %q", trecho)
		}
	}
}

func TestLinguagens(t *testing.T) {
	casos := map[string]string{"x.go": "go", "x.py": "python", "x.js": "javascript", "x.ts": "typescript", "x.txt": ""}
	for nome, quer := range casos {
		if got := LinguagemDoArquivo(nome); got != quer {
			t.Errorf("LinguagemDoArquivo(%s) = %q, esperado %q", nome, got, quer)
		}
	}
	if NormalizarLinguagem("py") != "python" || NormalizarLinguagem("TS") != "typescript" || NormalizarLinguagem("rust") != "" {
		t.Error("NormalizarLinguagem inesperado")
	}
}
