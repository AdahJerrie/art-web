#!/bin/bash
SERVER_URL="http://localhost:8080"
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0;0m'

echo -e "${BLUE}=== HTTP Resurgence Verification ===${NC}\n"

# Exercise 1: /method-inspector
echo -e "${BLUE}[Exercise 1: /method-inspector]${NC}"
R1=$(curl -s -X GET "$SERVER_URL/method-inspector")
if [[ "$R1" == *"GET"* ]]; then echo -e "${GREEN}✔ PASS: GET detected${NC}"; else echo -e "${RED}✘ FAIL: got '$R1'${NC}"; fi
R1P=$(curl -s -X POST "$SERVER_URL/method-inspector")
if [[ "$R1P" == *"POST"* ]]; then echo -e "${GREEN}✔ PASS: POST detected${NC}"; else echo -e "${RED}✘ FAIL: got '$R1P'${NC}"; fi

# Exercise 2: /echo
echo -e "\n${BLUE}[Exercise 2: /echo]${NC}"
R2=$(curl -s -X POST -d "Hello Go" "$SERVER_URL/echo")
if [[ "$R2" == *"Hello Go"* ]]; then echo -e "${GREEN}✔ PASS: body echoed${NC}"; else echo -e "${RED}✘ FAIL: got '$R2'${NC}"; fi
R2G=$(curl -s -o /dev/null -w "%{http_code}" -X GET "$SERVER_URL/echo")
if [ "$R2G" == "405" ]; then echo -e "${GREEN}✔ PASS: GET blocked with 405${NC}"; else echo -e "${RED}✘ FAIL: expected 405 got $R2G${NC}"; fi
