# 🚀 Quick Start

```
git clone https://github.com/NoSuchMailException/org-svc.git
cd org-svc
docker-compose up --build
```

API доступно по адресу:
`http://localhost:8080`

Для удобства тестирования есть файл:
`docs/api.http`

# Org Service

Сервис для управления департаментами и сотрудниками.  
Go + GORM + PostgreSQL + Goose + Docker Compose.

## 🚀 Возможности
- CRUD для департаментов
- Создание сотрудников внутри департамента
- Разделение слоёв (handler → service → repository)  
- SQL‑миграции через Goose  
- Полностью контейнеризованный запуск (db + migrations + app)

## 🧱 Архитектура проекта

Проект построен по классической многослойной структуре:

```
cmd/app/           — точка входа (main.go)
internal/
handler/           — HTTP-слой
service/           — бизнес-логика
repository/        — работа с БД
model/             — структуры данных
config/            — конфигурация приложения
migrations/        — SQL миграции Goose
Dockerfile         — multi-stage build
docker-compose.yml — инфраструктура проекта
```

### Интерфейсы и слои

Проект следует классической схеме:
handler → service (интерфейсы) → repository (интерфейсы) → DB

## 🐳 Запуск проекта

`docker-compose up --build`

Порядок запуска:
1. PostgreSQL поднимается и проходит healthcheck  
2. Контейнер `migrations` применяет SQL-миграции  
3. Контейнер `app` стартует только после успешных миграций  

Приложение доступно на:
http://localhost:8080

## 🗄️ Переменные окружения

Используются переменные окружения, передаваемые через Docker Compose:

| Переменная  | Значение | Описание                  |
|-------------|----------|---------------------------|
| DB_HOST     | db       | имя контейнера PostgreSQL |
| DB_USER     | user     | пользователь БД           |
| DB_PASSWORD | pass     | пароль                    |
| DB_NAME     | org      | имя базы                  |
| DB_PORT     | 5432     | порт PostgreSQL           |

Локально приложение использует дефолты через cmd/app/main.go `getEnv()`.

## 🧪 Тесты

Есть unit‑тесты HTTP‑слоя (`httptest`) с моками сервисов.  
Моки реализуют интерфейсы сервисов и лежат в `internal/handler/mocks_test.go`.

Запуск: `go test ./...`

## 🧬 Миграции Goose

Каталог миграций: `./migrations`

### Проверка статуса
`goose -dir ./migrations postgres "host=localhost user=user password=pass dbname=org sslmode=disable" status`

### Запуск миграций
`goose -dir ./migrations postgres "host=localhost user=user password=pass dbname=org sslmode=disable" up`

### Откат миграций
`goose -dir ./migrations postgres "host=localhost user=user password=pass dbname=org sslmode=disable" down`

В Docker миграции запускаются автоматически контейнером `migrations`.

## 📡 API

### Департаменты
- POST /departments/ — создать департамент  
- GET /departments/{id} — получить департамент  
- PATCH /departments/{id} — обновить департамент  
- DELETE /departments/{id} — удалить департамент  

### Сотрудники
- POST /departments/{id}/employees — создать сотрудника в департаменте {id}

### Бизнес‑правила
- Названия департаментов: trim, длина 1..200, уникальность в рамках одного parent  
- Нельзя создать цикл в дереве департаментов  
- Нельзя сделать департамент родителем самого себя  
- GET /departments/{id}: depth 1..5, include_employees=true по умолчанию  
- DELETE:  
  - cascade — каскадное удаление  
  - reassign — перенос сотрудников в указанный департамент

### Примеры запросов

Создать департамент:
```
POST /departments/
{
"name": "IT"
}
```

Создать сотрудника:
```
POST /departments/1/employees/
{
"full_name": "John Doe",
"position": "Developer"
}
```

Получить департамент:
`GET /departments/1?depth=2`

## 🧪 Локальный запуск без Docker

1. Запустить PostgreSQL
2. Применить миграции:
    `goose -dir ./migrations postgres "host=localhost user=postgres password=postgres dbname=orgdb sslmode=disable" up`
3. Запустить приложение:
    `go run cmd/app/main.go`

## 🛠️ Используемые технологии
- Go 1.26  
- GORM  
- PostgreSQL 16  
- Goose (миграции)  
- Docker / Docker Compose  
- Multi-stage Dockerfile  
