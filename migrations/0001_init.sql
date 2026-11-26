CREATE TABLE deliveries (
    number        TEXT PRIMARY KEY,
    customer      TEXT        NOT NULL,
    address       TEXT        NOT NULL,
    product       TEXT        NOT NULL,
    quantity      INT         NOT NULL CHECK (quantity > 0),
    delivery_date DATE        NOT NULL,
    status        TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE delivery_history (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    delivery_number TEXT        NOT NULL REFERENCES deliveries (number),
    task_id         TEXT        NOT NULL,
    action          TEXT        NOT NULL,
    author          TEXT        NOT NULL,
    old_status      TEXT        NOT NULL,
    new_status      TEXT        NOT NULL,
    changed_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ON delivery_history (delivery_number, id);

-- A sender may repeat a message. Ids are unique within one source.
CREATE TABLE processed_tasks (
    source       TEXT        NOT NULL,
    task_id      TEXT        NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (source, task_id)
);
