.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1260-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1260 demo
grafico:
	./bin/ara1260 grafico assets/grafico.svg
serve:
	./bin/ara1260 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1260 grafico /tmp/ara1260-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1260-grafico-check.svg
	./bin/ara1260 demo > /dev/null
	./bin/ara1260 analyze exemplo/contratos.json > /dev/null
clean:
	rm -f bin/.ara1260-bin
