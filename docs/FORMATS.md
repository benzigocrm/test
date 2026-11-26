# Форматы

## Входящий файл `IN_<id>_<YYYYMMDD>.xml`

Имя файла и `task_id` не обязаны совпадать. ERP загружает файл с расширением `.part` и переименовывает его,
когда загрузка закончена. ERP может добавлять новые поля без предупреждения, их нужно игнорировать.

```xml
<delivery_task>
  <task_id>101</task_id>
  <type>CREATE</type>
  <author>ivanova</author>
  <delivery>
    <number>D-1001</number>
    <customer>Кафе «Утро»</customer>
    <address>ул. Хлебная, 1</address>
    <product>Багет</product>
    <quantity>40</quantity>
    <delivery_date>2026-12-01</delivery_date>
  </delivery>
</delivery_task>
```

Для `CREATE` обязательны все поля. Для остальных задач — `task_id`, `type`, `author` и `number`.

## Исходящий файл `OUT_<id>_<YYYYMMDD>.xml`

```xml
<?xml version="1.0" encoding="UTF-8"?>
<delivery_task_result>
  <task_id>101</task_id>
  <delivery_number>D-1001</delivery_number>
  <status>ACCEPTED</status>
  <delivery_status>active</delivery_status>
  <processed_at>2026-11-25T06:31:48Z</processed_at>
</delivery_task_result>
```

```xml
<?xml version="1.0" encoding="UTF-8"?>
<delivery_task_result>
  <task_id>109</task_id>
  <delivery_number>D-1003</delivery_number>
  <status>REJECTED</status>
  <reason>delivery is cancelled and cannot become frozen</reason>
  <processed_at>2026-11-25T06:31:48Z</processed_at>
</delivery_task_result>
```

- `status`: `ACCEPTED`, `REJECTED` или `DUPLICATE`.
- `reason` есть только у `REJECTED` и `DUPLICATE`, `delivery_status` — только у `ACCEPTED`. Пустых элементов нет.

## HTTP API

| Запрос | Ответ |
|---|---|
| `GET /health` | `{"status":"ok"}` |
| `GET /api/v1/deliveries?status=active&limit=50` | список доставок |
| `GET /api/v1/deliveries/{number}` | доставка и её последнее изменение |
| `GET /api/v1/deliveries/{number}/history` | все изменения доставки, от старых к новым |

Доставка в списке:

```json
{
  "number": "D-1001",
  "customer": "Кафе «Утро»",
  "address": "ул. Хлебная, 1",
  "product": "Багет",
  "quantity": 40,
  "delivery_date": "2026-12-01",
  "status": "active",
  "created_at": "2026-11-25T06:31:48.551Z",
  "updated_at": "2026-11-25T06:31:48.551Z"
}
```

Списки приходят как `{"items": [...]}`. В карточке доставки есть ещё `last_change` — запись истории или `null`:

```json
{
  "delivery_number": "D-1004",
  "task_id": "108",
  "action": "UPDATE",
  "author": "petrov",
  "old_status": "frozen",
  "new_status": "active",
  "changed_at": "2026-11-25T06:31:48.565Z"
}
```

Ошибка: `{"error": "delivery D-0 not found"}` со статусом 400, 404, 409 или 500.
