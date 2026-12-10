# Bakery Bot

Сервис автоматизации доставок пекарни. Учётная система пекарни (ERP) кладёт в папку XML-файлы с задачами,
сервис применяет их к доставкам и пишет XML-файл с результатом в другую папку, откуда его забирает
логистическая компания. Состояние доставок видно через HTTP API.

```
exchange/inbound              PostgreSQL               exchange/outbound
IN_<id>_<дата>.xml    →    доставки, история    →    OUT_<id>_<дата>.xml
                                  ↓
                         HTTP API, порт 8090
```

## Правила

- Один файл — одна задача: `CREATE`, `UPDATE`, `FREEZE` или `CANCEL`.
- Задача меняет **только** ту доставку, номер которой в ней указан.
- `FREEZE`: доставка сохраняется, но не отправляется, пока её не разморозит `UPDATE`.
- `CANCEL` окончателен: отменённую доставку изменить нельзя.
- `UPDATE` меняет только те поля, которые есть в файле.
- ERP может прислать одну и ту же задачу повторно. Повтор не применяется, ответ — `DUPLICATE`.
- На каждый входящий файл есть ответ: `ACCEPTED`, `REJECTED` с причиной или `DUPLICATE`.
- Ошибка в данных — `REJECTED`. Технический сбой (например, недоступна база) — файл остаётся в `inbound`
  и обрабатывается при следующем опросе.
- Обработанный файл переезжает в `archive`, нечитаемый — в `quarantine`.
- Каждое изменение доставки попадает в историю: кто, когда, какой задачей.

Форматы файлов и ответов API: [docs/FORMATS.md](docs/FORMATS.md).
Как мы пишем код: [CONTRIBUTING.md](CONTRIBUTING.md).

## Запуск

Нужны Docker и Go 1.26.

```bash
make up         # собрать и запустить сервис и PostgreSQL
make generate   # положить примеры задач в exchange/inbound
make logs       # логи сервиса
make test       # тесты
make psql       # консоль базы
make reset      # остановить, удалить базу и файлы обмена
```

Сервис опрашивает `inbound` раз в несколько секунд. Чтобы начать с чистого состояния:
`make reset && make up && make generate`.

### Запуск без Docker и отладка

PostgreSQL остаётся в Docker (порт 5433 на localhost), сервис запускается на хосте с `config/dev.yaml`:

```bash
make db         # только PostgreSQL
make run        # go run ./cmd/bot; контейнер бота останавливается, чтобы освободить порт 8090
```

Для отладчика в IDE уже есть конфигурации `bot`: `.vscode/launch.json` (VS Code) и `.run/bot.run.xml` (GoLand).
Обе запускают `./cmd/bot` из корня проекта с `CONFIG_PATH=config/dev.yaml`. Перед запуском выполните `make db`.
Файлы обмена те же: `exchange/` в корне проекта.

## Что должно получиться

После `make generate` на чистом состоянии:

| Файл | Задача | Доставка | Результат |
|---|---|---|---|
| IN_101 – IN_104 | `CREATE` | D-1001 – D-1004 | `ACCEPTED`, active |
| IN_105 | `FREEZE` | D-1002 | `ACCEPTED`, frozen |
| IN_106 | `CANCEL` | D-1003 | `ACCEPTED`, cancelled |
| IN_107 | `FREEZE` | D-1004 | `ACCEPTED`, frozen |
| IN_108 | `UPDATE`, количество 90 | D-1004 | `ACCEPTED`, active |
| IN_109 | `FREEZE` | D-1003 | `REJECTED`: доставка отменена |
| IN_110 | `UPDATE` | D-9999 | `REJECTED`: доставки нет |
| IN_111 | повтор задачи 101 | D-1001 | `DUPLICATE` |
| IN_112 | обрезанный файл | — | `REJECTED`, файл в `quarantine` |

Итоговые статусы: D-1001 `active`, D-1002 `frozen`, D-1003 `cancelled`, D-1004 `active`. `inbound` пуст.

```bash
curl localhost:8090/api/v1/deliveries
curl localhost:8090/api/v1/deliveries/D-1004
curl localhost:8090/api/v1/deliveries/D-1004/history
```
