<p align="center">
  <img src="assets/logo.svg" width="96" alt="Estufa de vidro com uma muda florida e sua etiqueta de documentação">
</p>

<h1 align="center">ARA 711 — Documentação Viva</h1>

<p align="center"><em>Docs que nascem do código: cada função é uma muda, cada doc é a etiqueta.</em></p>

<p align="center">
  <img src="assets/demo.gif" width="820" alt="O regador atravessa a estufa e as mudas crescem: as documentadas florescem, os brotos sem etiqueta ficam pálidos">
</p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Estufa com três prateleiras (pedido.go, estoque.py, carrinho.js), vasos etiquetados por símbolo e higrômetro marcando 66,7% de cobertura">
</p>

O **Documentação Viva** lê o seu código-fonte e colhe a documentação que já
nasceu junto dele: comentários `//` acima de `func`/`type` em **Go**,
docstrings de `def`/`class` em **Python** e JSDoc `/** */` acima de
`function`/`const`/`class` em **JavaScript/TypeScript**. Com isso ele mede a
**cobertura de documentação** (por arquivo e geral), aponta os símbolos que
ainda estão sem etiqueta e **gera a referência em Markdown** — assinatura +
doc de cada símbolo — sem você escrever um arquivo de docs separado que
envelhece longe do código.

É o agente **711** da família ARA de ferramentas de engenharia locais e
privadas: Go só com a biblioteca padrão, sem rede, sem nuvem, sem conta,
sem telemetria. Seu código não sai da máquina.

## A ronda da estufa (demo)

`./bin/ara711 demo` analisa três fontes de exemplo da lojinha de mudas
(embarcadas no binário e também em [`exemplo/`](exemplo/)) e imprime sempre
os mesmos valores, em qualquer máquina ou clone:

| Arquivo | Linguagem | Documentados | Cobertura |
|---|---|---|---|
| `exemplo/pedido.go` | Go | 4/6 | 66,7% |
| `exemplo/estoque.py` | Python | 4/5 | 80,0% |
| `exemplo/carrinho.js` | JavaScript | 2/4 | 50,0% |
| **Total** | | **10/15** | **66,7%** |

Os 5 brotos sem etiqueta da demo: método `Total` e função `formatarMoeda`
(`pedido.go`), método `liberar` (`estoque.py`), funções `fecharCompra` e
`limparCarrinho` (`carrinho.js`). E as etiquetas lidas incluem, por exemplo,
“NovoPedido cria um pedido vazio para o cliente informado.” e “Reserva mudas
para um pedido.” — texto colhido direto dos comentários e docstrings.

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Canteiros de cobertura por arquivo: pedido.go 66,7%, estoque.py 80,0%, carrinho.js 50,0%">
</p>

O `assets/grafico.svg` acima é gerado pelo próprio agente
(`./bin/ara711 grafico`), de forma determinística byte a byte: cada arquivo
é um canteiro, o verde é o que tem etiqueta e a terra é o que espera doc.

## Como rodar

Requer Go 1.22+. O lançador compila o binário na primeira chamada:

```sh
./bin/ara711 demo                          # ronda da estufa (determinística, offline)
./bin/ara711 cobertura exemplo             # cobertura por arquivo + lista sem doc
./bin/ara711 cobertura ~/meu-projeto       # qualquer pasta (ou um arquivo .go/.py/.js/.ts)
./bin/ara711 gerar exemplo --saida docs.md # referência em Markdown
./bin/ara711 gerar ~/meu-projeto           # sem --saida, imprime no terminal
./bin/ara711 grafico                       # regenera assets/grafico.svg
./bin/ara711 serve                         # estufa web em http://127.0.0.1:7110
./bin/ara711 --help
./bin/ara711 --version
```

Saída real de `./bin/ara711 cobertura exemplo`:

```text
carrinho.js              javascript  2/ 4 documentados  50,0%
estoque.py               python      4/ 5 documentados  80,0%
pedido.go                go          4/ 6 documentados  66,7%
TOTAL                               10/15 documentados  66,7%

Sem documentação (5):
  - função fecharCompra (carrinho.js:19)
  - função limparCarrinho (carrinho.js:23)
  - método liberar (estoque.py:22)
  - método Total (pedido.go:29)
  - função formatarMoeda (pedido.go:37)
```

E um trecho real do Markdown gerado por `./bin/ara711 gerar exemplo`:

````markdown
### função `NovoPedido`

```go
func NovoPedido(cliente string) *Pedido
```

NovoPedido cria um pedido vazio para o cliente informado.

<sub>pedido.go:19</sub>
````

## O que ele reconhece

- **Go** (`.go`): `func`, métodos `func (r R) Nome(...)`, `type Nome struct/
  interface/...`, aliases `type Nome = ...` e tipos dentro de bloco
  `type ( ... )`. A doc é o bloco de comentários `//` (ou `/* */`) colado
  acima da declaração; o comentário de pacote não conta para o símbolo
  seguinte. Arquivos `*_test.go` ficam de fora da varredura de pasta.
- **Python** (`.py`): `def`, `async def` e `class` (métodos incluídos). A
  doc é a docstring `"""..."""`/`'''...'''` logo após a definição —
  comentário `#` comum não conta.
- **JavaScript/TypeScript** (`.js`, `.mjs`, `.cjs`, `.ts`, `.tsx`):
  `function`, arrow functions em `const`/`let`/`var`, `class`, `interface`,
  `type` e `enum` (com ou sem `export`). A doc é o bloco JSDoc `/** */`
  colado acima.
- Na varredura de pasta, ignora `.git`, `node_modules`, `vendor`,
  `__pycache__`, ambientes virtuais, `dist`/`build` e pastas ocultas.

É um analisador leve, linha a linha, sem parser completo de cada linguagem:
rápido e previsível, ideal para medir cobertura e gerar a referência do dia
a dia — não substitui o `go doc`/Sphinx/TypeDoc quando você precisa de
resolução de tipos.

## Interface web — a estufa

`./bin/ara711 serve` sobe a estufa em **http://127.0.0.1:7110** (só
localhost). Cada arquivo vira uma **prateleira de madeira** e cada símbolo um
**vaso de barro**: muda alta, verde e com flor quando tem documentação;
broto baixo e pálido quando falta a etiqueta. O **higrômetro** marca a
cobertura geral. Clicar numa **etiqueta** abre o caderno de campo com
assinatura, arquivo:linha e a doc lida do código. Na **bancada de plantio**
você cola um código (Go, Python ou JS/TS), planta e analisa na hora — e pode
baixar a referência `.md` gerada da análise atual.

## API JSON (local)

| Rota | O que faz |
|---|---|
| `GET /` | a estufa (HTML/CSS/JS inline, sem CDN) |
| `GET /api/health` | `{"status":"ok","agente":711,...}` |
| `GET /api/demo` | relatório + Markdown das fontes de exemplo |
| `POST /api/analisar` | corpo `{"nome":"ola.go","linguagem":"go","codigo":"..."}` → relatório + Markdown |

Exemplo:

```sh
curl -s -X POST http://127.0.0.1:7110/api/analisar \
  -H 'Content-Type: application/json' \
  -d '{"linguagem":"python","codigo":"def oi():\n    \"\"\"Devolve um olá.\"\"\"\n    return 1\n"}'
```

## Testes e Makefile

```sh
make test     # go vet + go test ./... (13 testes)
make demo     # ronda da estufa
make grafico  # regenera assets/grafico.svg
make assets   # regenera print.png e demo.gif (Python + PIL)
make check    # testes + grafico com diff byte a byte + demo/cobertura/gerar
make serve    # estufa em 127.0.0.1:7110
```

Os testes cobrem a extração nas três linguagens (incluindo bloco `type (...)`
em Go, `async def` em Python e `interface` em TS), cobertura e Markdown da
demo (15 símbolos, 10 documentados, 66,7%), varredura de pasta, determinismo
da demo e do gráfico, e o servidor via `httptest` (health, página, demo,
análise e erros).

## Privacidade

Tudo roda na sua máquina: o servidor escuta só em `127.0.0.1`, o código
colado na bancada é analisado em memória e não é gravado em disco, e nenhum
comando faz rede. Sem nuvem, sem IA, sem telemetria — só a biblioteca padrão
do Go.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
