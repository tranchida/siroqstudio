.PHONY: build-web build dev test clean

build-web:
	cd web && npm install && npm run build
	rm -rf internal/server/dist/*
	cp -r web/dist/* internal/server/dist/

build: build-web
	go build -o bin/siroqstudio ./cmd/siroqstudio

test:
	go test -race ./...

clean:
	rm -rf bin web/dist internal/server/dist/*
	touch internal/server/dist/.gitkeep
