up:
	docker-compose up --build

down:
	docker-compose down

test:
	docker-compose -f docker-compose.test.yaml up --build --abort-on-container-exit
	docker-compose -f docker-compose.test.yaml down -v

seed:
	docker-compose exec postgres psql -U postgres -d booking -c "\
		INSERT INTO rooms (name, description, capacity) VALUES \
		('Малая', 'Небольшая переговорка', 4), \
		('Большая', 'Просторная переговорка', 12) \
		ON CONFLICT DO NOTHING;"
