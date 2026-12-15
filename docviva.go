package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Simbolo é uma função, método, tipo ou classe encontrado no código-fonte,
// com a documentação que nasceu junto dele (ou a falta dela).
type Simbolo struct {
	Nome        string `json:"nome"`
	Tipo        string `json:"tipo"` // função, método, tipo, classe, interface
	Arquivo     string `json:"arquivo"`
	Linha       int    `json:"linha"`
	Assinatura  string `json:"assinatura"`
	Doc         string `json:"doc"`
	Documentado bool   `json:"documentado"`
	Exportado   bool   `json:"exportado"`
}

// ArquivoRel é o relatório de documentação de um arquivo-fonte.
type ArquivoRel struct {
	Arquivo      string    `json:"arquivo"`
	Linguagem    string    `json:"linguagem"`
	Total        int       `json:"total"`
	Documentados int       `json:"documentados"`
	Cobertura    float64   `json:"cobertura"` // 0–100
	Simbolos     []Simbolo `json:"simbolos"`
}

// Relatorio junta os arquivos analisados e a cobertura geral.
type Relatorio struct {
	Arquivos     []ArquivoRel `json:"arquivos"`
	Total        int          `json:"total"`
	Documentados int          `json:"documentados"`
	SemDoc       int          `json:"sem_documentacao"`
	Cobertura    float64      `json:"cobertura"` // 0–100
}

func cobertura(documentados, total int) float64 {
	if total == 0 {
		return 100
	}
	return float64(documentados) * 100 / float64(total)
}

// FmtPct formata um percentual no padrão pt-BR (vírgula decimal).
func FmtPct(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f%%", v), ".", ",", 1)
}

// LinguagemDoArquivo devolve a linguagem pela extensão, ou "" se não suportada.
func LinguagemDoArquivo(nome string) string {
	switch strings.ToLower(filepath.Ext(nome)) {
	case ".go":
		return "go"
	case ".py":
		return "python"
	case ".js", ".mjs", ".cjs":
		return "javascript"
	case ".ts", ".tsx":
		return "typescript"
	}
	return ""
}

// NormalizarLinguagem aceita apelidos (py, js, ts, golang) e devolve o nome canônico.
func NormalizarLinguagem(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "go", "golang":
		return "go"
	case "python", "py":
		return "python"
	case "javascript", "js":
		return "javascript"
	case "typescript", "ts":
		return "typescript"
	}
	return ""
}

func ehExportadoGo(nome string) bool {
	for _, r := range nome {
		return unicode.IsUpper(r)
	}
	return false
}

// AnalisarFonte extrai os símbolos de um único fonte já em memória.
func AnalisarFonte(arquivo, linguagem, fonte string) ArquivoRel {
	linguagem = NormalizarLinguagem(linguagem)
	if linguagem == "" {
		linguagem = LinguagemDoArquivo(arquivo)
	}
	var simbolos []Simbolo
	switch linguagem {
	case "go":
		simbolos = extrairGo(arquivo, fonte)
	case "python":
		simbolos = extrairPython(arquivo, fonte)
	case "javascript", "typescript":
		simbolos = extrairJS(arquivo, fonte)
	}
	if simbolos == nil {
		simbolos = []Simbolo{}
	}
	rel := ArquivoRel{Arquivo: arquivo, Linguagem: linguagem, Simbolos: simbolos, Total: len(simbolos)}
	for _, s := range simbolos {
		if s.Documentado {
			rel.Documentados++
		}
	}
	rel.Cobertura = cobertura(rel.Documentados, rel.Total)
	return rel
}

// MontarRelatorio soma os arquivos e calcula a cobertura geral.
func MontarRelatorio(arquivos []ArquivoRel) Relatorio {
	if arquivos == nil {
		arquivos = []ArquivoRel{}
	}
	r := Relatorio{Arquivos: arquivos}
	for _, a := range arquivos {
		r.Total += a.Total
		r.Documentados += a.Documentados
	}
	r.SemDoc = r.Total - r.Documentados
	r.Cobertura = cobertura(r.Documentados, r.Total)
	return r
}

var pastasIgnoradas = map[string]bool{
	".git": true, "node_modules": true, "vendor": true,
	"__pycache__": true, ".venv": true, "venv": true, "dist": true, "build": true,
}

// AnalisarPasta varre uma pasta (ou um arquivo único) procurando fontes
// .go, .py, .js/.ts. Arquivos *_test.go ficam de fora: a estufa cultiva a
// documentação do código de produção, não a dos testes.
func AnalisarPasta(raiz string) (Relatorio, error) {
	info, err := os.Stat(raiz)
	if err != nil {
		return Relatorio{}, err
	}
	var caminhos []string
	if !info.IsDir() {
		if LinguagemDoArquivo(raiz) == "" {
			return Relatorio{}, fmt.Errorf("extensão não suportada: %s (use .go, .py, .js ou .ts)", raiz)
		}
		caminhos = append(caminhos, raiz)
	} else {
		err = filepath.WalkDir(raiz, func(caminho string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if caminho != raiz && (pastasIgnoradas[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			if LinguagemDoArquivo(d.Name()) != "" {
				caminhos = append(caminhos, caminho)
			}
			return nil
		})
		if err != nil {
			return Relatorio{}, err
		}
	}
	sort.Strings(caminhos)
	var arquivos []ArquivoRel
	for _, c := range caminhos {
		dados, err := os.ReadFile(c)
		if err != nil {
			return Relatorio{}, err
		}
		nome := c
		if info.IsDir() {
			if rel, err := filepath.Rel(raiz, c); err == nil {
				nome = rel
			}
		} else {
			nome = filepath.Base(c)
		}
		arquivos = append(arquivos, AnalisarFonte(filepath.ToSlash(nome), "", string(dados)))
	}
	return MontarRelatorio(arquivos), nil
}

// SemDocumentacao lista os símbolos sem doc, na ordem dos arquivos.
func (r Relatorio) SemDocumentacao() []Simbolo {
	var fora []Simbolo
	for _, a := range r.Arquivos {
		for _, s := range a.Simbolos {
			if !s.Documentado {
				fora = append(fora, s)
			}
		}
	}
	return fora
}

func linguagemMarkdown(linguagem string) string {
	switch linguagem {
	case "python":
		return "python"
	case "javascript":
		return "js"
	case "typescript":
		return "ts"
	}
	return "go"
}

// GerarMarkdown produz a referência em Markdown a partir do relatório:
// assinatura + documentação de cada símbolo, arquivo a arquivo.
func GerarMarkdown(r Relatorio) string {
	var b strings.Builder
	b.WriteString("# Referência gerada pelo ARA 711 — Documentação Viva\n\n")
	fmt.Fprintf(&b, "Cobertura de documentação: **%s** (%d de %d símbolos documentados, %d sem documentação).\n",
		FmtPct(r.Cobertura), r.Documentados, r.Total, r.SemDoc)
	for _, a := range r.Arquivos {
		fmt.Fprintf(&b, "\n## `%s` (%s) — %s\n", a.Arquivo, a.Linguagem, FmtPct(a.Cobertura))
		if len(a.Simbolos) == 0 {
			b.WriteString("\n_Nenhum símbolo encontrado neste arquivo._\n")
			continue
		}
		for _, s := range a.Simbolos {
			fmt.Fprintf(&b, "\n### %s `%s`\n\n", s.Tipo, s.Nome)
			fmt.Fprintf(&b, "```%s\n%s\n```\n\n", linguagemMarkdown(a.Linguagem), s.Assinatura)
			if s.Documentado {
				b.WriteString(s.Doc + "\n")
			} else {
				b.WriteString("_Sem documentação._\n")
			}
			fmt.Fprintf(&b, "\n<sub>%s:%d</sub>\n", s.Arquivo, s.Linha)
		}
	}
	return b.String()
}

// ---- Go -----------------------------------------------------------------

var (
	reGoFunc   = regexp.MustCompile(`^func\s+([A-Za-z_]\w*)\s*(\[.*\])?\s*\(`)
	reGoMetodo = regexp.MustCompile(`^func\s*\(\s*[^)]*\)\s*([A-Za-z_]\w*)\s*(\[.*\])?\s*\(`)
	reGoTipo   = regexp.MustCompile(`^type\s+([A-Za-z_]\w*)\s+(\[.*\]\s*)?(struct|interface|map|chan|func|\[\]|<-|[A-Za-z_][\w.]*)\b`)
	reGoTipoEq = regexp.MustCompile(`^type\s+([A-Za-z_]\w*)\s*(\[.*\]\s*)?=`)
	reGoTipoBl = regexp.MustCompile(`^\s+([A-Za-z_]\w*)\s+(struct|interface)\b`)
)

// docGoAcima coleta o bloco de comentários // (ou /* */) colado acima da linha i.
func docGoAcima(linhas []string, i int) string {
	var partes []string
	for j := i - 1; j >= 0; j-- {
		t := strings.TrimSpace(linhas[j])
		if strings.HasPrefix(t, "//") {
			partes = append([]string{strings.TrimSpace(strings.TrimPrefix(t, "//"))}, partes...)
			continue
		}
		if strings.HasSuffix(t, "*/") {
			// bloco /* ... */ terminando logo acima
			var bloco []string
			for k := j; k >= 0; k-- {
				linha := strings.TrimSpace(linhas[k])
				linha = strings.TrimSuffix(linha, "*/")
				linha = strings.TrimPrefix(linha, "/*")
				linha = strings.TrimSpace(strings.TrimPrefix(linha, "*"))
				bloco = append([]string{linha}, bloco...)
				if strings.HasPrefix(strings.TrimSpace(linhas[k]), "/*") {
					break
				}
			}
			partes = append(bloco, partes...)
		}
		break
	}
	doc := strings.TrimSpace(strings.Join(partes, "\n"))
	if strings.HasPrefix(doc, "Package ") || strings.HasPrefix(doc, "package ") {
		return "" // comentário de pacote não documenta o símbolo seguinte
	}
	return doc
}

// assinaturaGo junta linhas até fechar os parênteses e tira a chave final.
func assinaturaGo(linhas []string, i int) string {
	sig := strings.TrimSpace(linhas[i])
	abertos := strings.Count(sig, "(") - strings.Count(sig, ")")
	for abertos > 0 && i+1 < len(linhas) {
		i++
		prox := strings.TrimSpace(linhas[i])
		sig += " " + prox
		abertos += strings.Count(prox, "(") - strings.Count(prox, ")")
	}
	sig = strings.TrimSpace(strings.TrimSuffix(sig, "{"))
	return sig
}

func extrairGo(arquivo, fonte string) []Simbolo {
	linhas := strings.Split(strings.ReplaceAll(fonte, "\r\n", "\n"), "\n")
	var simbolos []Simbolo
	emBlocoTipo := false
	for i, linha := range linhas {
		t := strings.TrimSpace(linha)
		if t == "type (" {
			emBlocoTipo = true
			continue
		}
		if emBlocoTipo && t == ")" {
			emBlocoTipo = false
			continue
		}
		var nome, tipo string
		switch {
		case reGoMetodo.MatchString(t):
			nome, tipo = reGoMetodo.FindStringSubmatch(t)[1], "método"
		case reGoFunc.MatchString(t):
			nome, tipo = reGoFunc.FindStringSubmatch(t)[1], "função"
		case reGoTipo.MatchString(t):
			nome, tipo = reGoTipo.FindStringSubmatch(t)[1], "tipo"
		case reGoTipoEq.MatchString(t):
			nome, tipo = reGoTipoEq.FindStringSubmatch(t)[1], "tipo"
		case emBlocoTipo && reGoTipoBl.MatchString(linha):
			nome, tipo = reGoTipoBl.FindStringSubmatch(linha)[1], "tipo"
		default:
			continue
		}
		doc := docGoAcima(linhas, i)
		simbolos = append(simbolos, Simbolo{
			Nome: nome, Tipo: tipo, Arquivo: arquivo, Linha: i + 1,
			Assinatura: assinaturaGo(linhas, i), Doc: doc,
			Documentado: doc != "", Exportado: ehExportadoGo(nome),
		})
	}
	return simbolos
}

// ---- Python -------------------------------------------------------------

var (
	rePyDef   = regexp.MustCompile(`^(\s*)(?:async\s+)?def\s+([A-Za-z_]\w*)\s*\(`)
	rePyClass = regexp.MustCompile(`^(\s*)class\s+([A-Za-z_]\w*)\s*(\(|:)`)
)

// docstringPython lê a docstring logo após a definição que começa na linha i
// (a definição pode ocupar várias linhas até o ':' final).
func docstringPython(linhas []string, i int) string {
	// avança até o fim da assinatura (parênteses fechados e linha com ':')
	abertos := 0
	j := i
	for ; j < len(linhas); j++ {
		abertos += strings.Count(linhas[j], "(") - strings.Count(linhas[j], ")")
		if abertos <= 0 && strings.Contains(linhas[j], ":") {
			break
		}
	}
	for k := j + 1; k < len(linhas); k++ {
		t := strings.TrimSpace(linhas[k])
		if t == "" {
			continue
		}
		for _, aspas := range []string{`"""`, "'''"} {
			if strings.HasPrefix(t, aspas) {
				resto := t[len(aspas):]
				if idx := strings.Index(resto, aspas); idx >= 0 {
					return strings.TrimSpace(resto[:idx])
				}
				partes := []string{resto}
				for m := k + 1; m < len(linhas); m++ {
					if idx := strings.Index(linhas[m], aspas); idx >= 0 {
						partes = append(partes, linhas[m][:idx])
						return strings.TrimSpace(strings.Join(partes, "\n"))
					}
					partes = append(partes, linhas[m])
				}
				return strings.TrimSpace(strings.Join(partes, "\n"))
			}
		}
		return "" // primeira instrução não é docstring
	}
	return ""
}

func extrairPython(arquivo, fonte string) []Simbolo {
	linhas := strings.Split(strings.ReplaceAll(fonte, "\r\n", "\n"), "\n")
	var simbolos []Simbolo
	for i, linha := range linhas {
		var nome, tipo, indent string
		if m := rePyDef.FindStringSubmatch(linha); m != nil {
			indent, nome, tipo = m[1], m[2], "função"
			if len(indent) > 0 {
				tipo = "método"
			}
		} else if m := rePyClass.FindStringSubmatch(linha); m != nil {
			indent, nome, tipo = m[1], m[2], "classe"
		} else {
			continue
		}
		// assinatura: junta linhas até fechar parênteses
		sig := strings.TrimSpace(linha)
		abertos := strings.Count(sig, "(") - strings.Count(sig, ")")
		for k := i + 1; abertos > 0 && k < len(linhas); k++ {
			prox := strings.TrimSpace(linhas[k])
			sig += " " + prox
			abertos += strings.Count(prox, "(") - strings.Count(prox, ")")
		}
		sig = strings.TrimSpace(strings.TrimSuffix(sig, ":"))
		doc := docstringPython(linhas, i)
		simbolos = append(simbolos, Simbolo{
			Nome: nome, Tipo: tipo, Arquivo: arquivo, Linha: i + 1,
			Assinatura: sig, Doc: doc, Documentado: doc != "",
			Exportado: !strings.HasPrefix(nome, "_"),
		})
	}
	return simbolos
}

// ---- JavaScript / TypeScript --------------------------------------------

var (
	reJSFunc  = regexp.MustCompile(`^(?:export\s+)?(?:default\s+)?(?:async\s+)?function\s*\*?\s*([A-Za-z_$][\w$]*)\s*\(`)
	reJSArrow = regexp.MustCompile(`^(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*(?::[^=]+)?=\s*(?:async\s*)?(\([^)]*\)|[A-Za-z_$][\w$]*)\s*(?::[^=]+)?=>`)
	reJSFnExp = regexp.MustCompile(`^(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*(?:async\s+)?function\s*\(`)
	reJSClass = regexp.MustCompile(`^(?:export\s+)?(?:default\s+)?(?:abstract\s+)?class\s+([A-Za-z_$][\w$]*)`)
	reJSInter = regexp.MustCompile(`^(?:export\s+)?interface\s+([A-Za-z_$][\w$]*)`)
	reJSType  = regexp.MustCompile(`^(?:export\s+)?type\s+([A-Za-z_$][\w$]*)\s*(<[^>]*>)?\s*=`)
	reJSEnum  = regexp.MustCompile(`^(?:export\s+)?(?:const\s+)?enum\s+([A-Za-z_$][\w$]*)`)
)

// jsdocAcima coleta o bloco /** ... */ colado acima da linha i.
func jsdocAcima(linhas []string, i int) string {
	if i == 0 {
		return ""
	}
	acima := strings.TrimSpace(linhas[i-1])
	if !strings.HasSuffix(acima, "*/") {
		return ""
	}
	var partes []string
	for j := i - 1; j >= 0; j-- {
		linha := strings.TrimSpace(linhas[j])
		ehInicio := strings.HasPrefix(linha, "/**") || strings.HasPrefix(linha, "/*")
		linha = strings.TrimSuffix(linha, "*/")
		linha = strings.TrimPrefix(linha, "/**")
		linha = strings.TrimPrefix(linha, "/*")
		linha = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(linha), "*"))
		partes = append([]string{linha}, partes...)
		if ehInicio {
			break
		}
		if j == 0 {
			return ""
		}
	}
	// descarta linhas vazias das bordas
	for len(partes) > 0 && partes[0] == "" {
		partes = partes[1:]
	}
	for len(partes) > 0 && partes[len(partes)-1] == "" {
		partes = partes[:len(partes)-1]
	}
	return strings.TrimSpace(strings.Join(partes, "\n"))
}

func extrairJS(arquivo, fonte string) []Simbolo {
	linhas := strings.Split(strings.ReplaceAll(fonte, "\r\n", "\n"), "\n")
	var simbolos []Simbolo
	for i, linha := range linhas {
		t := strings.TrimSpace(linha)
		var nome, tipo string
		switch {
		case reJSFunc.MatchString(t):
			nome, tipo = reJSFunc.FindStringSubmatch(t)[1], "função"
		case reJSArrow.MatchString(t):
			nome, tipo = reJSArrow.FindStringSubmatch(t)[1], "função"
		case reJSFnExp.MatchString(t):
			nome, tipo = reJSFnExp.FindStringSubmatch(t)[1], "função"
		case reJSClass.MatchString(t):
			nome, tipo = reJSClass.FindStringSubmatch(t)[1], "classe"
		case reJSInter.MatchString(t):
			nome, tipo = reJSInter.FindStringSubmatch(t)[1], "interface"
		case reJSType.MatchString(t):
			nome, tipo = reJSType.FindStringSubmatch(t)[1], "tipo"
		case reJSEnum.MatchString(t):
			nome, tipo = reJSEnum.FindStringSubmatch(t)[1], "tipo"
		default:
			continue
		}
		sig := t
		if idx := strings.Index(sig, "=>"); idx >= 0 {
			sig = strings.TrimSpace(sig[:idx+2])
		} else {
			sig = strings.TrimSpace(strings.TrimSuffix(sig, "{"))
		}
		doc := jsdocAcima(linhas, i)
		simbolos = append(simbolos, Simbolo{
			Nome: nome, Tipo: tipo, Arquivo: arquivo, Linha: i + 1,
			Assinatura: sig, Doc: doc, Documentado: doc != "",
			Exportado: strings.HasPrefix(t, "export") || ehExportadoGo(nome),
		})
	}
	return simbolos
}
