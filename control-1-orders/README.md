# Сервис заказов

REST API на Go и Chi. Заказы хранятся в памяти и сбрасываются при перезапуске.

## Запуск

Нужен Go 1.22 или новее. Из корня репозитория:

```bash
go run ./cmd/api
```

Сервер слушает `:8080`. Для другого адреса задайте `HTTP_ADDR`, например
`HTTP_ADDR=127.0.0.1:8081 go run ./cmd/api`.
Swagger UI: <http://localhost:8080/swagger/index.html>.
Как обновить спецификацию: [docs/README.md](docs/README.md).

## API

| Метод | Путь | Результат |
|---|---|---|
| `GET` | `/health` | `200`, `{"status":"ok"}` |
| `POST` | `/api/v1/orders` | `201`, созданный заказ |
| `GET` | `/api/v1/orders` | `200`, список в порядке создания |
| `GET` | `/api/v1/orders/{id}` | `200`, заказ |
| `PATCH` | `/api/v1/orders/{id}/status` | `200`, обновлённый заказ |
| `GET` | `/api/v1/orders/{id}/history` | `200`, история по времени |

```bash
curl -sS http://localhost:8080/api/v1/orders \
  -H 'Content-Type: application/json' \
  -d '{"items":[{"name":"Keyboard","quantity":2,"price":500000}]}'

curl -sS -X PATCH http://localhost:8080/api/v1/orders/1/status \
  -H 'Content-Type: application/json' \
  -d '{"status":"processing"}'
```

Для второго запроса замените `1` на ID из ответа первого. `price` и
`total_price` — целые числа в копейках. Первый заказ в примере стоит
`1000000` копеек. История доступна отдельным маршрутом и начинается с `new`.

Переходы: `new → processing`, `new → cancelled`, `processing → completed`
и `processing → cancelled`. Статусы `completed` и `cancelled` конечные.
Ошибки API возвращаются в формате `{"error":"…","code":"…"}`:
`400` — неверный ввод, `404` — заказ или маршрут не найден,
`405` — метод не поддерживается, `409` — переход запрещён, `500` — внутренняя ошибка.

## Устройство и проверка

`internal/handler` отвечает за HTTP и JSON, `internal/service` — за валидацию и
переходы статусов, `internal/repository/memory` — за хранение. Репозиторий
атомарно сохраняет новый статус вместе с историей. Access-лог в JSON содержит
`method`, `path`, `status`, `duration` (секунды) и `request_id`.

```bash
go test ./...
go test ./internal/service/... -cover
go test -race ./...
go vet ./...
go build ./...
```
