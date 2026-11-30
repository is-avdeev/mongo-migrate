# Миграции

Каталог для файлов миграций MongoDB. Файлы имеют формат JSON и именуются по
шаблону:

```
<timestamp>_<name>.up.json
<timestamp>_<name>.down.json
```

`<timestamp>` — 14 символов в формате `20060102150405`
(например, `20261012190011`). По этому префиксу определяется версия миграции и
порядок применения.

## Формат файла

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

- `database` — база данных, в которой выполняется команда. Если не указана,
  используется база по умолчанию (`-db` / `MONGO_MIGRATE_DB`).
- `arguments` — аргументы команды. Вложенные аргументы задаются через `values`.
- `halt_on_error` — прервать применение миграции при ошибке команды.
- `ignored_errors` — список подстрок; если текст ошибки содержит любую из них,
  ошибка игнорируется.
- `$adminUser`, `$serviceUser`, `$servicePassword` — подставляются из
  конфигурации.

Применённые версии хранятся в служебной коллекции `history` базы `migrations`
(настраивается через `-service-db` / `-service-collection`).
