# mongo-migrate

Простая система миграций для MongoDB. Применяет JSON-файлы с «сырыми» командами
MongoDB, отслеживает применённые версии в служебной коллекции и поддерживает
откат миграций (`down`).

## Структура проекта

```
cmd/mongo-migrate/   CLI: только разбор флагов и вызов внутренней логики
internal/migrator/   Основная логика: чтение файлов, Up/Down, трекинг версий
internal/config/     Загрузка конфигурации из env и флагов
migrations/          Файлы миграций (*.up.json / *.down.json)
pkg/migrate/         Публичное API для импорта в другие проекты
```

## Формат миграций

Файлы именуются по шаблону `<timestamp>_<name>.up.json` и
`<timestamp>_<name>.down.json`, где `<timestamp>` — 14 символов в формате
`20060102150405`. Подробнее — в [`migrations/README.md`](migrations/README.md).

Пример:

```json
{
  "commands": [
    {
      "database": "admin",
      "arguments": [
        {"key": "createUser", "value": "$serviceUser"},
        {"key": "pwd", "value": "$servicePassword"},
        {"key": "roles", "values": []}
      ],
      "halt_on_error": true,
      "ignored_errors": ["already exists"]
    }
  ]
}
```

Применённые версии хранятся в коллекции `history` базы `migrations` по
умолчанию. Коллекция и база настраиваются через флаги
`-service-db` / `-service-collection` или переменные окружения
`MONGO_MIGRATE_SERVICE_DB` / `MONGO_MIGRATE_SERVICE_COLLECTION`.

## CLI

Сборка:

```bash
go build -o mongo-migrate ./cmd/mongo-migrate
```

Применение и откат:

```bash
./mongo-migrate up   -uri "mongodb://localhost:27017" -path ./migrations
./mongo-migrate down -uri "mongodb://localhost:27017" -path ./migrations
```

Флаги (все значения можно задать через переменные окружения):

| Флаг | Переменная окружения | По умолчанию |
| --- | --- | --- |
| `-uri` | `MONGO_MIGRATE_URI` | `mongodb://localhost:27017` |
| `-db` | `MONGO_MIGRATE_DB` | `admin` |
| `-path` | `MONGO_MIGRATE_PATH` | `migrations` |
| `-service-db` | `MONGO_MIGRATE_SERVICE_DB` | `migrations` |
| `-service-collection` | `MONGO_MIGRATE_SERVICE_COLLECTION` | `history` |
| `-admin-user` | `MONGO_MIGRATE_ADMIN_USER` | — |
| `-service-user` | `MONGO_MIGRATE_SERVICE_USER` | — |
| `-service-password` | `MONGO_MIGRATE_SERVICE_PASSWORD` | — |
| `-auth-source` | `MONGO_MIGRATE_AUTH_SOURCE` | — |
| `-auth-mechanism` | `MONGO_MIGRATE_AUTH_MECHANISM` | — |
| `-username` | `MONGO_MIGRATE_USERNAME` | — |
| `-password` | `MONGO_MIGRATE_PASSWORD` | — |
| `-connect-timeout` | `MONGO_MIGRATE_CONNECT_TIMEOUT` | `10s` |
| `-selection-timeout` | `MONGO_MIGRATE_SELECTION_TIMEOUT` | `5s` |
| `-log-level` | `MONGO_MIGRATE_LOG_LEVEL` | `info` |

## Использование как библиотеки

```go
package main

import (
	"log"

	"github.com/is-avdeev/mongo-migrate/pkg/migrate"
	"go.mongodb.org/mongo-driver/mongo"
)

func main() {
	// db — уже подключённая база MongoDB.
	var db *mongo.Database

	if err := migrate.RunMigrations(db, "./migrations"); err != nil {
		log.Fatal(err)
	}
}
```

Для настройки истории, шаблонов и логгера используйте
`migrate.RunMigrationsContext` и `migrate.Options`:

```go
err := migrate.RunMigrationsContext(ctx, db, "./migrations", migrate.Options{
	ServiceDatabase:   "my_service",
	ServiceCollection: "migration_history",
	AdminUser:         "admin",
	ServiceUser:       "service",
	ServicePassword:   "secret",
	Logger:            logger.Sugar(), // совместим с *zap.SugaredLogger
})
```

Откат миграций: `migrate.RollbackMigrations` и
`migrate.RollbackMigrationsContext`.
