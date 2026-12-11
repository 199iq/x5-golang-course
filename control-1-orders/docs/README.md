# Swagger

Здесь хранятся сгенерированные файлы Swagger 2.0. После изменения аннотаций
обновите их из корня проекта:

```bash
go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g main.go -d cmd/api,internal/handler,internal/order -o docs --parseInternal
```

Для просмотра запустите `go run ./cmd/api` и откройте
<http://localhost:8080/swagger/index.html>.
