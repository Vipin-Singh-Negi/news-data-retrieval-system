#!/bin/bash

# Build script to verify all services compile successfully

set -e

echo "Building all services..."

echo "✓ Building API Gateway..."
go build -o bin/api-gateway cmd/api-gateway/main.go

echo "✓ Building LLM Bridge Service..."
go build -o bin/llm-bridge cmd/llm-bridge/main.go

echo "✓ Building Retrieval Service..."
go build -o bin/retrieval-service cmd/retrieval-service/main.go

echo "✓ Building Retrieval Bridge Service..."
go build -o bin/retrieval-bridge cmd/retrieval-bridge/main.go

echo "✓ Building Ranking Service..."
go build -o bin/ranking-service cmd/ranking-service/main.go

echo "✓ Building Data Importer..."
go build -o bin/importer cmd/importer/main.go

echo ""
echo "✅ All services built successfully!"
echo ""
echo "Binaries created in ./bin/ directory:"
ls -lh bin/
