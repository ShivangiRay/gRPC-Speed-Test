.PHONY: build up clients down demo slides clean

build:
	docker compose build

up:
	docker compose up -d server-go

clients:
	docker compose run --rm client-python
	docker compose run --rm client-node
	docker compose run --rm client-java

down:
	docker compose down

demo:
	bash scripts/demo.sh

slides:
	docker run --rm -v $(PWD)/docs:/home/marp/app marpteam/marp-cli slides.md -o slides.html

clean:
	docker compose down -v --remove-orphans


