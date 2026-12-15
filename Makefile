.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara688-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara688 demo

grafico:
	./bin/ara688 grafico assets/grafico.svg

serve:
	./bin/ara688 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara688 grafico /tmp/ara688-grafico-check.svg
	diff assets/grafico.svg /tmp/ara688-grafico-check.svg
	./bin/ara688 demo > /dev/null
	./bin/ara688 avaliar exemplo/contexto-exemplo.json > /dev/null
	./bin/ara688 simular exemplo/contexto-exemplo.json > /dev/null

clean:
	rm -f bin/.ara688-bin
