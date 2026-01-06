.PHONY: build install link

build:
	go build -o raindrop .

install:
	go install .

link: build
	sudo ln -sf $(PWD)/raindrop /usr/local/bin/raindrop
