.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1300-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1300 demo
grafico:
	./bin/ara1300 grafico assets/grafico.svg
serve:
	./bin/ara1300 serve
assets:
	python3 tools/make_assets.py
check: test
	out="$${TMPDIR:-/tmp}/ara1300-grafico-check.svg"; ./bin/ara1300 grafico "$$out"; diff assets/grafico.svg "$$out"
	./bin/ara1300 demo > /dev/null
	./bin/ara1300 curate exemplo/acervo.json > /dev/null
clean:
	rm -f bin/.ara1300-bin
