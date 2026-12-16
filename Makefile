# ARA 214 — Eventos Comunitários
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara214-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara214 demo

grafico:
	./bin/ara214 grafico assets/grafico.svg

serve:
	./bin/ara214 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara214 grafico /tmp/ara214-grafico-check.svg
	diff assets/grafico.svg /tmp/ara214-grafico-check.svg
	./bin/ara214 demo > /dev/null
	./bin/ara214 planejar exemplo/agenda.json > /dev/null

clean:
	rm -f bin/.ara214-bin
