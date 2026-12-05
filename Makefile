.PHONY: build check install

build:
	npm --prefix frontend ci
	npm --prefix frontend run build
	mkdir -p build
	CGO_ENABLED=1 go build -tags production,gtk3 -o build/rashin-v2 .

check:
	npm --prefix frontend run check
	CGO_ENABLED=1 go test -tags production,gtk3 .

install: build
	./install.sh
