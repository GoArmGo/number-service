# Number Service

Простой HTTP-сервис на Go для хранения и получения чисел.  
Сервис позволяет:

- Добавлять число через POST `/numbers`.
- Получать отсортированный список чисел через GET `/numbers`.

## API

### Add Number

**POST** `/numbers`

**Request Body:**

```json
{
	"value": 2
}
```

Запуск через Docker Compose
Собрать и запустить сервис:

docker-compose up --build -d

Примеры запросов
Добавление чисел:

curl -X POST http://localhost:8080/numbers \
 -H "Content-Type: application/json" \
 -d '{"value": 3}'

curl -X POST http://localhost:8080/numbers \
 -H "Content-Type: application/json" \
 -d '{"value": 2}'

curl -X POST http://localhost:8080/numbers \
 -H "Content-Type: application/json" \
 -d '{"value": 1}'

Получение всех чисел:

curl http://localhost:8080/numbers
