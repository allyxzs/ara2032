.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2032-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2032 demo
grafico:
	./bin/ara2032 grafico assets/grafico.svg
serve:
	./bin/ara2032 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2032 grafico /tmp/ara2032-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2032-grafico-check.svg
	./bin/ara2032 demo > /dev/null
	./bin/ara2032 audit exemplo/home.json > /dev/null
clean:
	rm -f bin/.ara2032-bin
