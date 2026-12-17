.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1148-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1148 demo
grafico:
	./bin/ara1148 grafico assets/grafico.svg
serve:
	./bin/ara1148 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1148 grafico /tmp/ara1148-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1148-grafico-check.svg
	./bin/ara1148 demo > /dev/null
	./bin/ara1148 plan exemplo/apoio.json > /dev/null
clean:
	rm -f bin/.ara1148-bin
