# TutorSpace

HTTP API для индивидуальных занятий. Репетитор приглашает ученика, публикует интервалы и проверяет решения. После принятия приглашения ученик может бронировать занятия и получать задания.

## Локальный запуск

Нужны Docker с Compose и Python 3 для сквозной проверки. Команды выполняются из корня репозитория.

```sh
cp .env.example .env
docker compose --profile check up --build -d
curl --retry 15 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:8080/readyz
curl --retry 15 --retry-connrefused --retry-delay 1 -fsS http://127.0.0.1:8081/readyz
python scripts/domain_test.py
```

В PowerShell для первого шага подходит `Copy-Item .env.example .env`. Профиль `check` запускает второй экземпляр API с той же БД. Миграции выполняются перед запуском обоих. Ожидаемые результаты — `{"status":"ready"}` на двух портах и успешные тесты бронирования и домашних заданий. Без профиля запускается один API. Остановка стенда с сохранением данных — `docker compose --profile check down`. Для тестов используйте отдельный проект Compose и учебные данные.

## HTTP API

Тело запроса — JSON до 4096 байт. При входе сервер выдаёт токен на 24 часа. Защищённые маршруты принимают его в заголовке `Authorization: Bearer <token>`. Идентификаторы объектов — UUID, время — RFC 3339 с часовым поясом. Списки возвращают массивы JSON. Для операций без полей тело не требуется.

| Действие | Метод и путь | Поля JSON |
|---|---|---|
| Регистрация / вход | POST /api/register, POST /api/login | login, password; при регистрации также name, role (tutor или student) |
| Профиль / выход | GET /api/me, POST /api/logout | — |
| Пригласить ученика / посмотреть свои связи | POST /api/links, GET /api/links | student_id при приглашении |
| Принять / прекратить связь | POST /api/links/{id}/accept, DELETE /api/links/{id} | — |
| Создать интервал / посмотреть интервалы | POST /api/slots, GET /api/slots | starts_at, ends_at при создании |
| Бронь / свои занятия / отмена | POST /api/slots/{id}/book, GET /api/bookings, DELETE /api/bookings/{id} | Отмена использует ID брони |
| Выдать задание / список / чтение | POST /api/homework, GET /api/homework, GET /api/homework/{id} | student_id, description, due_at при создании |
| Сохранить решение | PUT /api/homework/{id}/solution | text |
| Проверить решение | POST /api/homework/{id}/grade | revision из просмотренного решения, grade (целое 0–10), comment |

Описание и решение — до 2000 символов, комментарий — до 1000, с общим ограничением JSON-тела. После прекращения связи сохраняется доступ исходных участников к старым работам и занятиям. Истёкший срок задания допускает отправку. Время в расписании хранится с точностью PostgreSQL до микросекунды.

## Материалы защиты

- [Паспорт](PROJECT.md), [требования](docs/requirements.md), [угрозы](docs/threat-model.md), [решения](docs/design-decisions.md).
- [Свидетельства, разбор результатов и решение о выпуске](docs/release.md).
- [Распределение задач и подтверждённый вклад](CONTRIBUTIONS.md), [использование ИИ](AI_USAGE.md).
- [Сквозные проверки](scripts/domain_test.py), [конфигурация CI](.github/workflows/test.yml). С отдельной мигрированной PostgreSQL задайте TEST_DATABASE_URL, затем выполните `go test -count=1 ./...` и `go vet ./...`. В Linux CI дополнительно включён детектор гонок Go.
