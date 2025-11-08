#!/bin/bash

# Startup script for all microservices
# This script starts all services in the background with proper logging

set -e

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Create logs directory
mkdir -p logs

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}   News Retrieval System - Startup${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Function to start a service
start_service() {
    local name=$1
    local binary=$2
    local port=$3
    
    echo -e "${YELLOW}Starting $name on port $port...${NC}"
    nohup ./bin/$binary > logs/${name}.log 2>&1 &
    echo $! > logs/${name}.pid
    echo -e "${GREEN}✓ $name started (PID: $(cat logs/${name}.pid))${NC}"
}

# Check if infrastructure is running
echo -e "${YELLOW}Checking infrastructure...${NC}"
if ! docker ps | grep -q postgres; then
    echo -e "${YELLOW}PostgreSQL not running. Starting infrastructure...${NC}"
    make setup || docker-compose up -d
    echo -e "${GREEN}✓ Infrastructure started${NC}"
    echo -e "${YELLOW}Waiting for services to be ready...${NC}"
    sleep 5
fi

# Start services in order
echo ""
echo -e "${BLUE}Starting microservices...${NC}"
echo ""

start_service "llm-bridge" "llm-bridge" "8081"
sleep 2

start_service "retrieval-service" "retrieval-service" "8082"
sleep 2

start_service "retrieval-bridge" "retrieval-bridge" "8084"
sleep 2

start_service "ranking-service" "ranking-service" "8083"
sleep 2

start_service "api-gateway" "api-gateway" "8080"
sleep 2

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}   All services started successfully!${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo -e "${BLUE}Service Status:${NC}"
echo -e "  • LLM Bridge:        ${GREEN}http://localhost:8081${NC}"
echo -e "  • Retrieval Service: ${GREEN}http://localhost:8082${NC}"
echo -e "  • Retrieval Bridge:  ${GREEN}http://localhost:8084${NC}"
echo -e "  • Ranking Service:   ${GREEN}http://localhost:8083${NC}"
echo -e "  • API Gateway:       ${GREEN}http://localhost:8080${NC}"
echo ""
echo -e "${BLUE}Logs:${NC}"
echo -e "  View logs with: ${YELLOW}tail -f logs/<service-name>.log${NC}"
echo ""
echo -e "${BLUE}Stop services:${NC}"
echo -e "  Run: ${YELLOW}./stop.sh${NC}"
echo ""
