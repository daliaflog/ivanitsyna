# Запуск календаря

Выполните `make run`. По умолчанию сервер слушает порт 8080 и хранит события в памяти.
Для PostgreSQL задайте CALENDAR_DSN и выполните `psql "$CALENDAR_DSN" -v ON_ERROR_STOP=1 -f migrations/001_events.sql`.
Пользователю миграций нужно право создания расширения btree_gist.
Интервалы полуоткрытые, начало включено. Пересечения проверяются в рамках одного владельца.
RemindBefore задаётся в наносекундах, отсутствие значения отключает напоминание.

Сервис сверяет user_id с владельцем события. Для проверки личности вызывающего нужна внешняя аутентификация.

HTTP API использует POST /events, PUT и DELETE /events/{id}?user_id=u, GET /events/{day|week|month}?date=2026-01-01.
Время задаётся в RFC3339, начало дня в UTC. Для месяца передавайте первое число.
Пример тела запроса
```json
{"ID":"1","Title":"Встреча","UserID":"u","Start":"2026-01-01T10:00:00Z","End":"2026-01-01T11:00:00Z"}
```
Для make generate нужны protoc 28.3, protoc-gen-go v1.35.2 и protoc-gen-go-grpc v1.5.1 в PATH.

Для напоминаний примените также migrations/002_notifications.sql.
Задайте CALENDAR_AMQP и CALENDAR_DSN, затем запустите bin/calendar_scheduler и bin/calendar_sender.
Всем процессам можно передать --config. Interval задаёт период опроса.
Публикация подтверждается брокером до фиксации транзакции. При сбое между этими действиями возможна повторная доставка.
Тест TestPostgresNotifications запускайте только на отдельной пустой базе с OTUS_TEST_DSN, он проверяет в том числе удаление старых событий.

## Контейнеры

Для Docker Compose v2 используйте make up и make down. С отдельным docker-compose добавьте COMPOSE=docker-compose.
Запускайте make integration-tests без запущенного основного стенда, чтобы освободить порты 8080 и 9090.
Тестовый проект использует отдельный том и удаляет его после завершения.
При ручном запуске примените все SQL-файлы по имени, включая 003_deliveries.sql.
Для теста на отдельной базе задайте CALENDAR_DSN, CALENDAR_AMQP и CALENDAR_URL,
запустите три процесса и выполните go test -count=1 -tags integration -v ./integration.

Поле `LogFile` задаёт путь к файлу журнала API. При пустом значении журнал выводится только в stdout.
