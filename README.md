# Log Rules Linter

Пользовательский линтер для Go, обеспечивающий соблюдение стандартов логирования в проектах.

Линтер интегрируется с `golangci-lint` как плагин и проверяет лог-сообщения в соответствии с внутренними требованиями к качеству и безопасности

---

## ✨ Возможности

- Проверка, что лог-сообщение начинается со строчной буквы
- Проверка, что сообщение написано только на английском языке
- Запрет эмодзи и специальных символов
- Обнаружение потенциально чувствительных данных
- Поддержка нескольких логгеров
- Работа в виде плагина для `golangci-lint`

---

## 📦 Поддерживаемые логгеры

- `log/slog`
- `go.uber.org/zap` (Logger and SugaredLogger)

---

# 📋 Проверяемые правила

## 1. Лог-сообщение должно начинаться со строчной буквы

### ✅ Корректно

```go
logger.Info("user created successfully")
```

### ❌ Некорректно

```go
logger.Info("User created successfully")
```

---

## 2. Лог-сообщения должны быть на английском языке

Линтер проверяет, что сообщения содержат только латинские символы.

### ✅ Корректно

```go
logger.Info("failed to connect to database")
```

### ❌ Некорректно

```go
logger.Info("не удалось подключиться к базе данных")
```

---

## 3. Лог-сообщения не должны содержать специальные символы или эмодзи

Запрещены:

- Эмодзи
- Декоративные символы
- Пунктуация

### ✅ Корректно

```go
logger.Info("request processing started")
```

### ❌ Некорректно

```go
logger.Info("request started 🚀")
logger.Info("request started!!!")
```

---

## 4. Лог-сообщения не должны содержать чувствительные данные

Линтер проверяет наличие потенциально чувствительных ключевых слов, таких как:

- `password`
- `passwd`
- `pwd`
- `token`
- `secret`
- `apikey`
- `api_key`
- `auth`
- `authorization`
- `creditcard`
- `credit_card`
- `card_number`
- `cvv`
- `ssn`

### ❌ Некорректно

```go
logger.Info("user password is invalid")
```

---

# 🏗 Архитектура

Линтер построен с использованием:

- `golang.org/x/tools/go/analysis`
- Анализа AST (абстрактного синтаксического дерева)
- Извлечения строковых литералов из вызовов логгера

## Общий процесс работы

1. Анализатор обходит AST
2. Обнаруживает вызовы логгеров (slog, zap)
3. Извлекает первый строковый аргумент
4. Применяет правила валидации
5. Формирует диагностические сообщения

# 📁 Структура проекта

```
loglint/
├── analyzer/
│   ├── testData/
│   │   └── src/
│   │       ├── example/
│   │       │   └── example.go
│   │       └── go.uber.org/
│   │           └── zap/
│   │               └── zap.go
│   ├── analyzer_test.go
│   ├── analyzer.go
│   ├── logger.go
│   ├── rules.go
│   └── sensitive.go
├── cmd/
│   └── loglint/
│       └── main.go
├── .golangci.yml
└── go.mod
```

## Описание структуры

- **analyzer/** — основная логика анализа на базе `go/analysis`
  - `analyzer.go` — определение и регистрация анализатора
  - `logger.go` — логика обнаружения вызовов логгеров (`slog`, `zap`)
  - `rules.go` — реализация правил валидации
  - `sensitive.go` — логика обнаружения чувствительных данных
  - `analyzer_test.go` — unit-тесты с использованием `analysistest`
  - `testData/` — тестовые файлы для анализатора

- **cmd/loglint/** — точка входа плагина
  - `main.go` — инициализация плагина для golangci-lint

- **.golangci.yml** — пример конфигурации
- **go.mod** — определение модуля

# 🚀 Установка

## Сборка плагина

```bash
go build -buildmode=plugin -o logrules.so ./cmd/logrules
```

# Конфигурация golangci-lint

## Настройка `.golangci.yml`

```yml
linters-settings:
  custom:
    logrules:
      path: ./logrules.so
      description: Enforces log message rules
      original-url: github.com/your-org/logrules
      settings: {}

linters:
  enable:
    - logrules
```

---

# 🧪 Тестирование

Запуск unit-тестов:

```bash
go test ./...
```

Тесты анализатора используют:

```bash
golang.org/x/tools/go/analysis/analysistest
```

Тестовые файлы расположены в testdata/.

---

# 🔍 Запуск без golangci-lint

Анализатор можно запустить напрямую:

```bash
go vet -vettool=$(which logrules) ./...
```

---

# ⚠ Ограничения

- Анализируются только строковые литералы
- Динамически формируемые сообщения игнорируются
- Обнаружение чувствительных данных основано на ключевых словах
- Проверка английского языка является эвристической (на основе Unicode)

# 🛣 Планы развития

- Настраиваемый список ключевых слов
- Настраиваемый список допустимых символов
- Поддержка дополнительных логгеров
- Autofix для правила строчной буквы
- Возможность включения/отключения отдельных правил

# 📝 Пример вывода

# 🤝 Участие в разработке. Сотрудничество

1. Fork the repository
2. Create a feature branch
3. Add tests for new rules
4. Ensure all tests pass
5. Submit a pull request
