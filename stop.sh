#!/bin/bash

# Stop all microservices

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}Stopping all services...${NC}"
echo ""

# Function to stop a service
stop_service() {
    local name=$1
    if [ -f "logs/${name}.pid" ]; then
        pid=$(cat logs/${name}.pid)
        if kill -0 $pid 2>/dev/null; then
            kill $pid
            echo -e "${GREEN}✓ Stopped $name (PID: $pid)${NC}"
        else
            echo -e "${YELLOW}⚠ $name was not running${NC}"
        fi
        rm -f logs/${name}.pid
    else
        echo -e "${YELLOW}⚠ No PID file found for $name${NC}"
    fi
}

# Stop services
stop_service "api-gateway"
stop_service "ranking-service"
stop_service "retrieval-bridge"
stop_service "retrieval-service"
stop_service "llm-bridge"

echo ""
echo -e "${GREEN}All services stopped${NC}"
