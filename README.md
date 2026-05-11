# Todo API на Go

Простой REST API для управления задачами.  
Проект сделан для практики Go backend: HTTP handlers, PostgreSQL, repository layer, JSON, фильтры и пагинация.

## Стек

- Go
- PostgreSQL
- database/sql
- chi router
- godotenv

## Возможности

- Создание задачи
- Получение списка задач
- Получение задачи по ID
- Обновление задачи
- Удаление задачи
- Поиск по `title` и `description`
- Фильтр по `done`
- Пагинация через `limit` и `offset`

## Структура проекта

todo-api/
├── cmd/
├── models/
├── repository/
├── handlers/
├── go.mod
├── go.sum
└── README.md