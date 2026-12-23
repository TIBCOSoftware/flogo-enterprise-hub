# Retail Order Hub — Flogo 3 Shared Library, REST and MCP

An online store takes orders. The business logic (check the order, price it, add sales tax and shipping, save it, keep an audit trail) is written **once**, in a Flogo 3 **shared library**. One Flogo app exposes that logic through **two channels**:

- a **REST API** for systems and websites, configured from the API spec that ships *inside* the library, and
- an **MCP server** so an AI assistant can place and look up orders as tools.

Both channels call the same library flows, so a rule change in the library (for example the free-shipping threshold) applies to REST and MCP at the same time.

```
RetailCommons  (shared library project  ->  RetailCommons.fglib)
  flows        PlaceOrder · GetOrder · ListOrders
               ValidateOrder · CalculateTotals · BuildErrorResponse · AuditLog
  connection   RetailDB (PostgreSQL, settings from app properties)
  spec         OrderAPI.json (OpenAPI 3)
  schemas      Order · OrderLine · OrderSummary · ApiError
  properties   RetailDB.*, Store.TaxRate, Store.FreeShippingThreshold, Store.ShippingFee, Store.Currency

OrderService   (app; flogolibs/RetailCommons.fglib)
  REST trigger  Retail_Order_API   port 18080   spec = "RetailCommons - OrderAPI"
    POST /orders          -> RestPlaceOrder_POST  -> library PlaceOrder   -> 201 | 400 | 500
    GET  /orders/{id}     -> RestGetOrder_GET     -> library GetOrder     -> 200 | 404
    GET  /orders?status=  -> RestListOrders_GET   -> library ListOrders   -> 200
  MCP trigger   RetailOrderMCP     port 18081   path /mcp
    place_order · get_order · list_orders  -> the same library flows
```

Store rules (all amounts in USD):

| Rule | Where |
|---|---|
| Customer must exist; at least one item; product must exist; quantity 1–99; enough stock | `ValidateOrder` (SQL) |
| Prices always come from the product catalog, never from the caller | `ValidateOrder` |
| Sales tax = `Store.TaxRate` (7.25%) | `CalculateTotals` |
| Free shipping when the items total `Store.FreeShippingThreshold` ($50) or more, otherwise `Store.ShippingFee` ($5.99) | `CalculateTotals` (if/otherwise mapping and a conditional array item) |
| The order, its lines and the stock change are saved in one SQL statement | `PlaceOrder` |
| Every placed or rejected order is audited with its channel (`REST` or `MCP`) | `AuditLog` |

## Flogo 3 features in this sample

| Feature | Where to look |
|---|---|
| Project-folder apps (`app.fgmd`, `flows/`, `triggers/`, `connections/`, `schemas/`, `specs/`, `tests/`) | both projects |
| Shared library (`.fglib` in `flogolibs/`), library flows called with **Start a SubFlow** | `OrderService` flows |
| Library API spec selected on the REST trigger | `Retail_Order_API` trigger |
| Library connection and properties; app properties override library properties of the same name | `RetailDB`, `Store.TaxRate` |
| MCP server trigger with tool titles and read-only/idempotent hints | `RetailOrderMCP` trigger |
| Branching with conditions, error handler, Retry on Error | `PlaceOrder`, `GetOrder`, `ValidateOrder` |
| If/otherwise mapping and **Add Conditions to Array Items** | `CalculateTotals` |
| Array mapping (`@foreach`) | `ValidateOrder`, `GetOrder`, `ListOrders` |
| Unit tests with mocks and test suites | `PricingRules`, `OrderApiRouting` |

## Prerequisites

- VS Code with the **TIBCO Flogo® Extension for Visual Studio Code (Flogo 3)**, 3.0.3 or later
- PostgreSQL 14 or later, with `psql`
- An MCP client to try the tools (for example VS Code Copilot Chat in agent mode, or the MCP Inspector)

## 1. Create the database

```bash
cd database
psql -U postgres -f 01_create_database.sql
psql -U retail_app -d retail_order_hub -f 02_schema_and_seed.sql      # password: retail_app
```

This creates the `retail_order_hub` database, a `retail_app` login, 5 demo customers (`C1001`–`C1005`), 8 products and two existing orders (`1001`, `1002`). Re-run the second script at any time to reset the data.

If your database is not on `localhost:5432`, change `RetailDB.Host` / `RetailDB.Port` in **OrderService** → `app.fgprops` (app values override the library's).

## 2. Open the projects

1. Open the `Retail-Order-Hub` folder in VS Code.
2. In **FLOGO3: WORKSPACE APPS EXPLORER** you see `RetailCommons` (the library source) and `OrderService` (the app).
3. Expand **OrderService → Dependencies** to see the library's flows, connection, spec and schemas (read-only).

## 3. Run the app

Run **OrderService** from the Flogo 3 extension (Run / Build). When it starts, the log shows the REST API on port `18080` and the MCP server on port `18081`.

## 4. Try the REST API

```bash
# Place an order (2 mice + 1 mug = $62.48 -> free shipping)
curl -s -X POST http://localhost:18080/orders \
  -H "Content-Type: application/json" \
  -d '{"customerId":"C1003","items":[{"sku":"SKU-MOUSE","quantity":2},{"sku":"SKU-MUG","quantity":1}]}'

# A small order pays shipping
curl -s -X POST http://localhost:18080/orders \
  -H "Content-Type: application/json" \
  -d '{"customerId":"C1004","items":[{"sku":"SKU-NOTES","quantity":1}]}'

# Break some rules -> 400 with one entry per problem
curl -s -X POST http://localhost:18080/orders \
  -H "Content-Type: application/json" \
  -d '{"customerId":"C9999","items":[{"sku":"SKU-LAMP","quantity":1},{"sku":"SKU-NOPE","quantity":1}]}'

# Where is my order?
curl -s http://localhost:18080/orders/1002

# Unknown order -> 404
curl -s http://localhost:18080/orders/999999

# Recent orders, all or by status
curl -s http://localhost:18080/orders
curl -s "http://localhost:18080/orders?status=NEW"
```

## 5. Try the MCP tools

Add the server to your MCP client. For VS Code, create `.vscode/mcp.json`:

```json
{
  "servers": {
    "retail-order-hub": { "type": "http", "url": "http://localhost:18081/mcp" }
  }
}
```

Then ask the assistant, for example:

- "Where is order 1002?"
- "Show me all NEW orders."
- "Order 3 insulated water bottles for customer C1005."

Check the audit trail to see which channel placed each order:

```sql
SELECT audit_id, order_id, event, channel, details, created_at FROM order_audit ORDER BY audit_id;
```

## 6. Change the library and re-package it

1. Edit a flow in **RetailCommons** (for example change `Store.FreeShippingThreshold` in its `app.fgprops`).
2. In **FLOGO3: WORKSPACE APPS EXPLORER**, right-click **RetailCommons** → **Package as a Flogo Library (.fglib)**, select all flows, the connection, the spec and the schemas, and export it to `OrderService/flogolibs/`. Keep the file name `RetailCommons.fglib`.
3. Run **OrderService** again: both REST and MCP use the new rule.

## 7. Run the unit tests

Open the **Testing** view in VS Code and run the `PricingRules` suite (RetailCommons) and the `OrderApiRouting` suite (OrderService).

---

> **Note:** Flogo 3 is a Tech Preview. This sample is provided as-is for learning and demonstration; review and test it before using any part of it elsewhere.
