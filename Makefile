.PHONY: help up down restart logs ps clean setup-ollama setup-kafka health backup shell-postgres shell-redis shell-kafka test-ollama stats setup build start stop

help:
	@echo 'Usage: make [target]'
	@echo ''
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

up:
	@echo "🚀 Starting infrastructure..."
	docker-compose up -d
	@sleep 10
	@make health

down:
	@echo "🛑 Stopping all containers..."
	docker-compose down

health:
	@echo "🏥 Checking health..."
	@docker exec news-postgres pg_isready -U newsuser -d news_db 2>/dev/null && echo "✅ PostgreSQL OK" || echo "❌ PostgreSQL not ready"
	@docker exec news-redis redis-cli -a redispass PING 2>/dev/null && echo "✅ Redis OK" || echo "❌ Redis not ready"
	@docker exec news-kafka kafka-broker-api-versions --bootstrap-server localhost:9092 >/dev/null 2>&1 && echo "✅ Kafka OK" || echo "❌ Kafka not ready"

setup-ollama:
	@echo "📥 Pulling Mistral model..."
	ollama pull mistral
	ollama list

setup-kafka:
	@echo "📝 Creating Kafka topics..."
	@docker exec news-kafka kafka-topics --bootstrap-server localhost:9092 --create --if-not-exists --topic query.new --partitions 5 --replication-factor 1 2>/dev/null || true
	@docker exec news-kafka kafka-topics --bootstrap-server localhost:9092 --list

logs:
	docker-compose logs -f

shell-postgres:
	docker exec -it news-postgres psql -U newsuser -d news_db

shell-redis:
	docker exec -it news-redis redis-cli -a redispass

build:
	./build.sh

start:
	./start.sh

stop:
	./stop.sh

setup: up setup-kafka
	@echo "\n✅ Setup complete!"
	@echo "  PostgreSQL: localhost:5432 (newsuser/newspass/news_db)"
	@echo "  Redis:      localhost:6379 (password: redispass)"
	@echo "  Kafka:      localhost:9092"
	@echo ""
	@echo "Next: ollama serve (in new terminal), then make setup-ollama"
