CREATE ROLE orders_user WITH LOGIN PASSWORD 'orders_user_password';

CREATE SCHEMA IF NOT EXISTS svc AUTHORIZATION orders_user;

-- Основная таблица заказов
CREATE TABLE IF NOT EXISTS svc.orders (
    order_uid    TEXT PRIMARY KEY,
    track_number TEXT NOT NULL,
    entry        TEXT,
    locale       TEXT,
    internal_signature TEXT,
    customer_id  TEXT,
    delivery_service TEXT,
    shardkey     TEXT,
    sm_id        INTEGER,
    date_created TIMESTAMPTZ,
    oof_shard    TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Доставка (one-to-one)
CREATE TABLE IF NOT EXISTS svc.deliveries (
    order_uid TEXT PRIMARY KEY REFERENCES svc.orders(order_uid) ON DELETE CASCADE,
    name      TEXT,
    phone     TEXT,
    zip       TEXT,
    city      TEXT,
    address   TEXT,
    region    TEXT,
    email     TEXT
);

-- Платеж (one-to-one)
CREATE TABLE IF NOT EXISTS svc.payments (
    order_uid     TEXT PRIMARY KEY REFERENCES svc.orders(order_uid) ON DELETE CASCADE,
    transaction   TEXT,
    request_id    TEXT,
    currency      TEXT,
    provider      TEXT,
    amount        BIGINT,
    payment_dt    BIGINT,
    bank          TEXT,
    delivery_cost BIGINT,
    goods_total   BIGINT,
    custom_fee    BIGINT
);

-- Позиции заказа (items) — many-to-one
CREATE TABLE IF NOT EXISTS svc.items (
    id           BIGSERIAL PRIMARY KEY,
    order_uid    TEXT NOT NULL REFERENCES svc.orders(order_uid) ON DELETE CASCADE,
    chrt_id      BIGINT,
    track_number TEXT,
    price        BIGINT,
    rid          TEXT,
    name         TEXT,
    sale         INTEGER,
    size         TEXT,
    total_price  BIGINT,
    nm_id        BIGINT,
    brand        TEXT,
    status       SMALLINT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_orders_track_number ON svc.orders(track_number);
CREATE INDEX IF NOT EXISTS idx_orders_customer_id ON svc.orders(customer_id);
CREATE INDEX IF NOT EXISTS idx_orders_date_created ON svc.orders(date_created);

CREATE INDEX IF NOT EXISTS idx_items_order_uid ON svc.items(order_uid);
CREATE INDEX IF NOT EXISTS idx_items_nm_id ON svc.items(nm_id);
CREATE INDEX IF NOT EXISTS idx_items_rid ON svc.items(rid);

GRANT USAGE ON SCHEMA svc TO orders_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA svc TO orders_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA svc GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO orders_user;
