package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
)

// respostaAnalise é o JSON devolvido por /api/demo e /api/analisar.
type respostaAnalise struct {
	Relatorio Relatorio `json:"relatorio"`
	Markdown  string    `json:"markdown"`
}

type pedidoAnalise struct {
	Nome      string `json:"nome"`
	Linguagem string `json:"linguagem"`
	Codigo    string `json:"codigo"`
}

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"status": "ok", "agente": 711, "nome": "Documentação Viva", "versao": versao,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		rel := RelatorioDemo()
		escreverJSON(w, http.StatusOK, respostaAnalise{Relatorio: rel, Markdown: GerarMarkdown(rel)})
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, http.StatusMethodNotAllowed, map[string]string{"erro": "use POST com {nome, linguagem, codigo}"})
			return
		}
		var pedido pedidoAnalise
		dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
		if err := dec.Decode(&pedido); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		linguagem := NormalizarLinguagem(pedido.Linguagem)
		if strings.TrimSpace(pedido.Linguagem) != "" && linguagem == "" {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "linguagem não suportada: use go, python, javascript ou typescript"})
			return
		}
		nome := path.Base(strings.TrimSpace(pedido.Nome))
		if nome == "." || nome == "/" || nome == "" {
			ext := map[string]string{"go": "colado.go", "python": "colado.py", "javascript": "colado.js", "typescript": "colado.ts"}
			nome = ext[linguagem]
			if nome == "" {
				nome = "colado.go"
			}
		}
		if linguagem == "" {
			linguagem = LinguagemDoArquivo(nome)
		}
		if linguagem == "" {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "linguagem não suportada: use go, python, javascript ou typescript"})
			return
		}
		if strings.TrimSpace(pedido.Codigo) == "" {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "cole algum código para plantar na estufa"})
			return
		}
		rel := MontarRelatorio([]ArquivoRel{AnalisarFonte(nome, linguagem, pedido.Codigo)})
		escreverJSON(w, http.StatusOK, respostaAnalise{Relatorio: rel, Markdown: GerarMarkdown(rel)})
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 711 — Documentação Viva: estufa em http://%s (só local, Ctrl+C para fechar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
