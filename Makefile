.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1548-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1548 demo
grafico:
	./bin/ara1548 grafico assets/grafico.svg
serve:
	./bin/ara1548 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1548 grafico /tmp/ara1548-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1548-grafico-check.svg
	./bin/ara1548 demo > /dev/null
	./bin/ara1548 explain exemplo/cenario.json > /dev/null
clean:
	rm -f bin/.ara1548-bin
