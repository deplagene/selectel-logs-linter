# Selectel Logs Linter

Набор кастомных анализаторов для проверки лог-сообщений в Go:

- `firstletter`: сообщение должно начинаться со строчной буквы
- `english`: сообщение должно быть на английском языке
- `specialchars`: сообщение не должно содержать спецсимволы и эмодзи
- `sensitivedata`: сообщение не должно содержать потенциально чувствительные данные

## Локальный запуск анализаторов

```bash
go run ./cmd/logslinter ./...
```

## Интеграция с golangci-lint (Module Plugin)

Сборка кастомного бинаря:

```bash
golangci-lint custom -v
```

Запуск проверки:

```bash
./custom-gcl run --config=.golangci.custom.yml ./...
```

Проверка загрузки плагина:

```bash
./custom-gcl linters | rg selectellogs
```

## Через Taskfile

```bash
task lint
task lint-custom
```
