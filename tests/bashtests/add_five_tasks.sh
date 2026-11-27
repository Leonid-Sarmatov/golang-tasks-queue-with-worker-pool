curl -X POST http://localhost:8080/enqueue \
  -H "Content-Type: application/json" \
  -d '{
    "id": "1",
    "payload": "задача 1",
    "max_attempts": 3
  }'

curl -X POST http://localhost:8080/enqueue \
  -H "Content-Type: application/json" \
  -d '{
    "id": "2",
    "payload": "задача 2",
    "max_attempts": 5
  }'

curl -X POST http://localhost:8080/enqueue \
  -H "Content-Type: application/json" \
  -d '{
    "id": "3",
    "payload": "задача без возможности повторить выполнение",
    "max_attempts": 0
  }'

curl -X POST http://localhost:8080/enqueue \
  -H "Content-Type: application/json" \
  -d '{
    "id": "4",
    "payload": "задача с некорректными данными",
    "max_attempts": -10
  }'

curl -X POST http://localhost:8080/enqueue \
  -H "Content-Type: application/json" \
  -d '{
    "id": "5",
    "payload": "задача 5",
    "max_attempts": 3
  }'
