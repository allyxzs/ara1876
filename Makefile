.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1876-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1876 demo
grafico:
	./bin/ara1876 grafico assets/grafico.svg
serve:
	./bin/ara1876 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1876 grafico /tmp/ara1876-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1876-grafico-check.svg
	./bin/ara1876 demo > /dev/null
	./bin/ara1876 plan exemplo/modes.json > /dev/null
clean:
	rm -f bin/.ara1876-bin
