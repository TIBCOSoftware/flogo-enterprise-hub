-- Retail Order Hub: tables and demo data (USD).
-- Run as the application role against the new database:
--   psql -U retail_app -d retail_order_hub -f 02_schema_and_seed.sql
-- Safe to re-run: it drops and recreates the sample tables.

DROP TABLE IF EXISTS order_audit;
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;
DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS customers;

CREATE TABLE customers (
  customer_id  VARCHAR(10)  PRIMARY KEY,
  display_name VARCHAR(100) NOT NULL,
  email        VARCHAR(120) NOT NULL,
  state        CHAR(2)      NOT NULL
);

CREATE TABLE products (
  sku        VARCHAR(20)   PRIMARY KEY,
  name       VARCHAR(100)  NOT NULL,
  unit_price NUMERIC(10,2) NOT NULL CHECK (unit_price >= 0),
  stock      INTEGER       NOT NULL CHECK (stock >= 0)
);

CREATE TABLE orders (
  order_id    SERIAL        PRIMARY KEY,
  customer_id VARCHAR(10)   NOT NULL REFERENCES customers(customer_id),
  status      VARCHAR(20)   NOT NULL DEFAULT 'NEW'
                            CHECK (status IN ('NEW', 'SHIPPED', 'DELIVERED', 'CANCELLED')),
  subtotal    NUMERIC(10,2) NOT NULL,
  tax         NUMERIC(10,2) NOT NULL,
  shipping    NUMERIC(10,2) NOT NULL,
  total       NUMERIC(10,2) NOT NULL,
  currency    CHAR(3)       NOT NULL DEFAULT 'USD',
  channel     VARCHAR(10)   NOT NULL,
  created_at  TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE TABLE order_items (
  order_id   INTEGER       NOT NULL REFERENCES orders(order_id),
  line_no    INTEGER       NOT NULL,
  sku        VARCHAR(20)   NOT NULL REFERENCES products(sku),
  quantity   INTEGER       NOT NULL CHECK (quantity BETWEEN 1 AND 99),
  unit_price NUMERIC(10,2) NOT NULL,
  line_total NUMERIC(10,2) NOT NULL,
  PRIMARY KEY (order_id, line_no)
);

CREATE TABLE order_audit (
  audit_id   SERIAL      PRIMARY KEY,
  order_id   INTEGER     NULL,
  event      VARCHAR(30) NOT NULL,
  channel    VARCHAR(10) NOT NULL,
  details    TEXT        NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO customers (customer_id, display_name, email, state) VALUES
  ('C1001', 'Demo Shopper 1', 'shopper1@example.com', 'CA'),
  ('C1002', 'Demo Shopper 2', 'shopper2@example.com', 'TX'),
  ('C1003', 'Demo Shopper 3', 'shopper3@example.com', 'NY'),
  ('C1004', 'Demo Shopper 4', 'shopper4@example.com', 'WA'),
  ('C1005', 'Demo Shopper 5', 'shopper5@example.com', 'FL');

INSERT INTO products (sku, name, unit_price, stock) VALUES
  ('SKU-MOUSE',   'Wireless Mouse',               24.99, 120),
  ('SKU-CHARGER', 'USB-C Charger 65W',            19.99,  80),
  ('SKU-STAND',   'Aluminum Laptop Stand',        39.99,  35),
  ('SKU-HEADSET', 'Noise-Cancelling Headphones', 129.00,  15),
  ('SKU-MUG',     'Ceramic Coffee Mug',           12.50, 200),
  ('SKU-BOTTLE',  'Insulated Water Bottle',       18.00,  60),
  ('SKU-NOTES',   'Notebook 3-Pack',               9.99, 150),
  ('SKU-LAMP',    'LED Desk Lamp',                34.99,   0);

-- Two existing orders so "Where is my order?" works on a fresh database.
INSERT INTO orders (order_id, customer_id, status, subtotal, tax, shipping, total, currency, channel, created_at) VALUES
  (1001, 'C1001', 'SHIPPED', 49.98, 3.62, 5.99, 59.59, 'USD', 'REST', now() - interval '3 days'),
  (1002, 'C1002', 'NEW',    129.00, 9.35, 0.00, 138.35, 'USD', 'REST', now() - interval '1 day');

INSERT INTO order_items (order_id, line_no, sku, quantity, unit_price, line_total) VALUES
  (1001, 1, 'SKU-MOUSE',    2,  24.99,  49.98),
  (1002, 1, 'SKU-HEADSET',  1, 129.00, 129.00);

INSERT INTO order_audit (order_id, event, channel, details) VALUES
  (1001, 'ORDER_PLACED', 'REST', 'Seed order'),
  (1002, 'ORDER_PLACED', 'REST', 'Seed order');

-- New orders start after the seed orders.
SELECT setval(pg_get_serial_sequence('orders', 'order_id'), 1002);
