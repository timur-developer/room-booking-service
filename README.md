# Room Booking Service


Room Booking Service - backend-сервис для управления и бронирования переговорных комнат.

Администратор создает переговорки и задает расписание их доступности, система формирует 30-минутные слоты, а пользователь просматривает свободное время, создает бронь и при необходимости отменяет ее.

Сервис реализован как REST API на Go с PostgreSQL. Доступ к операциям разделен по ролям `admin` и `user` через JWT: администратор управляет комнатами, расписаниями и просматривает все бронирования, пользователь работает со своими бронями.

## Quick Start

```bash
make up
```

После старта:
- API: `http://localhost:8080`
- Swagger UI: `http://localhost:8080/swagger/index.html`

Проверка readiness:

```bash
curl http://localhost:8080/_info
```

```json
{"status":"ok"}
```

Нужны только:
- Docker
- Docker Compose / `docker compose`

## Manual Testing

Swagger UI здесь используется как основной способ ручной проверки без Postman.

Важно: в Swagger UI в окне `Authorize` токен нужно вставлять в формате `Bearer <token>`. Если вставить только сам JWT без префикса `Bearer`, защищенные endpoint будут отвечать `401`.

Пример:

```text
Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

Минимальный сценарий:

1. Получить admin token через `POST /dummyLogin`:
```json
{"role":"admin"}
```
2. Создать комнату через `POST /rooms/create`.
3. Создать расписание через `POST /rooms/{roomId}/schedule/create`.
4. Получить user token через `POST /dummyLogin`:
```json
{"role":"user"}
```
5. Посмотреть комнаты через `GET /rooms/list`.
6. Посмотреть доступные слоты через `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD`.
7. Создать бронь через `POST /bookings/create`.
8. Проверить бронь через `GET /bookings/my`.
9. Отменить бронь через `POST /bookings/{bookingId}/cancel`.

Бонусные эндпоинты:
- `POST /register`
- `POST /login`

## Seed Data

`make seed` не нужен для запуска проекта. Он только ускоряет ручную проверку на готовых данных.

```bash
make seed
```

После этого в БД появляются:
- 2 тестовые комнаты;
- 2 расписания;
- 6 слотов;
- 1 активная бронь;
- 1 отмененная бронь.

Без `seed` приложение полностью работоспособно, просто данные нужно создавать через API.

## Automated Tests

```bash
go test ./...
```

Для просмотра покрытия:

```bash
go test ./... -cover
```

Эта команда показывает процент покрытия тестами по пакетам и помогает быстро оценить, насколько хорошо покрыты основные слои приложения.

Общее тестовое покрытие проекта: `58.9%`.

Integration и E2E тесты используют отдельные тестовые БД и запускаются отдельно от обычного локального запуска проекта.

Запуск с нуля:

1. Поднять postgres:

```bash
docker compose up -d postgres
```

2. Создать тестовые базы:

```bash
docker compose exec -T postgres psql -U postgres -c "DROP DATABASE IF EXISTS room_booking_test;"
docker compose exec -T postgres psql -U postgres -c "DROP DATABASE IF EXISTS room_booking_e2e_test;"
docker compose exec -T postgres psql -U postgres -c "CREATE DATABASE room_booking_test;"
docker compose exec -T postgres psql -U postgres -c "CREATE DATABASE room_booking_e2e_test;"
```

3. Задать переменные окружения.

Для PowerShell:

```bash
$env:TEST_DB_DSN="postgres://postgres:postgres@localhost:5432/room_booking_test?sslmode=disable"
$env:TEST_E2E_DB_DSN="postgres://postgres:postgres@localhost:5432/room_booking_e2e_test?sslmode=disable"
```

Для `cmd`:

```bash
set TEST_DB_DSN=postgres://postgres:postgres@localhost:5432/room_booking_test?sslmode=disable
set TEST_E2E_DB_DSN=postgres://postgres:postgres@localhost:5432/room_booking_e2e_test?sslmode=disable
```

Если вы запускаете команды из PowerShell, используйте именно вариант с `$env:...`, а не `set`.

4. Запустить integration-тесты:

```bash
go test -tags=integration ./internal/repository/... -v
```

5. Запустить E2E-тесты:

```bash
go test -tags=integration ./tests/e2e -v
```

E2E покрывают обязательные сценарии из ТЗ: создание комнаты -> расписание -> бронь и отмену брони.

## Load Testing

Нагрузочное тестирование проводилось с помощью `k6` для самого нагруженного endpoint из ТЗ: `GET /rooms/{roomId}/slots/list`.

Проверялись 2 сценария:
- `hot path` для даты внутри окна предгенерации;
- `cold path` для даты вне окна, где используется lazy materialization fallback.

Ключевые результаты локального прогона:
- `hot path`: `avg=2.33ms`, `p95=3.33ms`, `0%` ошибок, `8445` запросов за прогон;
- `cold path`: `avg=6.8ms`, `p95=10.72ms`, `0%` ошибок, `440` запросов за прогон.

Артефакты прогонов:
- [`loadtest/hot_result.txt`](loadtest/hot_result.txt)
- [`loadtest/cold_unique_result.txt`](loadtest/cold_unique_result.txt)

Вывод: выбранная стратегия для `slots/list` хорошо себя показала на практике. Основной путь по предсгенерированным слотам остается очень быстрым, а fallback на даты вне окна тоже работает стабильно и без ошибок.

## Useful Commands

```bash
make up                # запустить сервис
make down              # приостановить сервис
make reset             # приостановить сервис и полностью удалить данные
make seed              # добавить тестовые комнаты, расписания, слоты и брони
make lint              # проверить код линтером
make lint-integration  # проверить integration-код и тесты линтером
make swagger           # пересобрать Swagger документацию
```