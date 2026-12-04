# avito-prep

Подготовка к стажировке бэкенд-разработчика на Go (Авито). В репозитории три части:
учебные упражнения, пет-проект с REST API и разбор алгоритмических задач.

## Структура

| Папка | Что внутри |
|-------|------------|
| [`projects/goodsapi`](projects/goodsapi) | REST API на Go и PostgreSQL: слои handler → service → store, миграции, тесты |
| [`projects/csvstat`](projects/csvstat), [`projects/ping`](projects/ping) | небольшие учебные проекты (CLI и HTTP) |
| [`algos`](algos) | решения задач LeetCode с идеей, сложностью и статусом, таблица в [`algos/README.md`](algos/README.md) |
| [`sql`](sql) | SQL-упражнения и эксперименты с индексами и `EXPLAIN ANALYZE` |
| [`notes`](notes) | конспекты по неделям |
| [`exercises`](exercises) | мелкие упражнения по Go, повторы проектов |

## goodsapi: быстрый старт

Нужны Go 1.22 и новее, PostgreSQL и [`goose`](https://github.com/pressly/goose) для миграций.

```bash
cd projects/goodsapi

# адрес базы (пример для локального Postgres)
export DATABASE_URL='postgres://USER:PASSWORD@127.0.0.1:5432/goodsapi_dev?sslmode=disable'

# применить миграции
goose -dir migrations postgres "$DATABASE_URL" up

# запустить сервис (порт берётся из PORT, по умолчанию 8080)
go run .
```

Эндпоинты:

| Метод и путь | Что делает |
|--------------|------------|
| `GET /health` | проверка, что сервис жив |
| `GET /goods`, `GET /goods/{id}` | список товаров и один товар |
| `POST /goods` | создать товар |
| `PUT /goods/{id}` | обновить товар |
| `DELETE /goods/{id}` | удалить товар |
| `POST /shops/{shopID}/purchase` | купить товар в магазине: `{"good_id": 1, "quantity": 2}` |

Покупка возвращает `204` при успехе, `409`, если остатка не хватает, и `404`, если товара нет в этом магазине.
Остаток защищён транзакцией с `SELECT ... FOR UPDATE`, поэтому параллельные покупки не уводят его в минус.

## Тесты

```bash
cd projects/goodsapi
go test ./...
```

Тесты с базой пропускаются, если не задана `DATABASE_URL`. Они используют отдельную базу `goodsapi_test`
(адрес берётся из `DATABASE_URL` с заменой имени базы), в ней должны быть применены миграции.
Бытовые тесты работают на подделке хранилища и базы не требуют.

## Алгоритмы

Решения на C++ (часть на Python и Go), разложены по темам. В начале каждого файла шапка: идея, сложность,
заметка о ловушках и статус (`сам` или `с подсказками`). Полная таблица: [`algos/README.md`](algos/README.md).