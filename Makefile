.PHONY: build test vet demo serve grafico assets check

build:
	go build -o /tmp/ara404-bin ./cmd/ara404

test:
	go test ./...

vet:
	go vet ./...

demo:
	./bin/ara404 demo

serve:
	./bin/ara404 serve

grafico:
	./bin/ara404 grafico > assets/grafico.svg

assets:
	python3 tools/make_gifs.py

check: vet test
	./bin/ara404 grafico | diff - assets/grafico.svg
	./bin/ara404 demo > /dev/null
