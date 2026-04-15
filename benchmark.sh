#!/bin/bash

# 1. Создаем большой файл (примерно 100 МБ текста)
echo "Generating test data..."
for i in {1..1000000}; do echo "Line $i: Some random text with occasional ERROR message"; done > ./test_data/bigdata.log

# 2. Считаем время для системного grep
echo "--- Original grep ---"
time grep "ERROR" ./test_data/bigdata.log > /dev/null

# 3. Считаем время для distgrep (на 2 воркера)
echo "--- Distgrep (distributed) ---"
# Мы просим docker-compose запустить сервис master и выполнить команду поиска
# Воркеры уже должны быть запущены (docker-compose up -d worker1 worker2
time docker compose run --rm master -nodes worker1:50051,worker2:50051 "ERROR" /logs/bigdata.log > /dev/null

# Очистка
rm ./test_data/bigdata.log
