.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara711-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara711 demo

grafico:
	./bin/ara711 grafico assets/grafico.svg

serve:
	./bin/ara711 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara711 grafico /tmp/ara711-grafico-check.svg
	diff assets/grafico.svg /tmp/ara711-grafico-check.svg
	./bin/ara711 demo > /dev/null
	./bin/ara711 cobertura exemplo > /dev/null
	./bin/ara711 gerar exemplo > /dev/null

clean:
	rm -f bin/.ara711-bin
