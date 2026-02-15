include .env
export

## development
# creale link on config in src/backend: "ln -sr config.json src/backend/config.json"
run-dev.backend:
	cd src/backend && go run main.go --config config.json
run-dev.frontend:
	cd src/frontend && pnpm run dev

## docker
docker.up:
	sudo docker-compose up -d --build --remove-orphans
docker.down:
	sudo docker-compose down --remove-orphans
docker.build:
	sudo docker-compose build

# Создать бэкап схемы
ddl.dump:
	pg_dump --host=$(PGHOST) --port=$(PGPORT) --username=$(PGUSER) --dbname=megaplan --create --format=plain --schema=depir_inventory_control --schema-only > depir_inventory_control.sql
