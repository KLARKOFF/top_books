.PHONY: build run dev

build:
	go build -v -o build/

run:
	go run .

dev: build
	./build/top_books
