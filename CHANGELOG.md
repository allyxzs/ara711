# Changelog

## 1.0.0 — 2026-12-15

- Primeira versão do ARA 711 — Documentação Viva.
- Extração de símbolos e documentação de fontes Go (comentários `//` acima
  de `func`/`type`), Python (docstrings de `def`/`class`) e JS/TS (JSDoc
  `/** */` acima de `function`/`const`/`class`/`interface`/`type`).
- Cobertura de documentação por arquivo e geral, com lista dos símbolos
  sem documentação (`cobertura <pasta>`).
- Geração de referência em Markdown a partir do código
  (`gerar <pasta> [--saida docs.md]`).
- Demo determinística offline com as fontes de `exemplo/`
  (15 símbolos, 10 documentados, cobertura de 66,7%).
- Estufa web local em `127.0.0.1:7110`: prateleiras por arquivo, vasos e
  etiquetas por símbolo, bancada para colar código e baixar a referência.
- `grafico.svg` de cobertura gerado pelo próprio código, determinístico.
