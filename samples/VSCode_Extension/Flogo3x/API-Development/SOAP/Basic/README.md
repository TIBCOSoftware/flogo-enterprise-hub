# SOAP Basic — Order Service & REST Client — Flogo 3

## Overview

Many back-office systems (ERP, order management, billing) still expose their functions as SOAP web services. This
sample shows both sides of that integration with **TIBCO Flogo® 3**, using two folder-based apps:

- **`OrderService`** publishes an order lookup service as a SOAP 1.1 web service from a WSDL, with the
  **Receive SOAP Request** trigger. It answers an order, or one of the two faults that the WSDL declares: `InvalidOrderId` for a
  malformed id and `OrderNotFound` for an unknown order.
- **`OrderAPI`** is a REST API that a web or mobile front end can call. It calls the SOAP service with
  the **Invoke SOAP Service** activity and answers the order as JSON, or turns each SOAP fault into an HTTP error.

| Building block | Activity / Trigger | What it shows |
|---|---|---|
| **Receive SOAP Request** | SOAP trigger | Publishes the operations of a WSDL (document/literal) and serves the WSDL itself at `?wsdl` |
| **Invoke SOAP Service** | SOAP activity | Calls an operation described by a WSDL file; the endpoint comes from an app property |
| **ReceiveHTTPMessage** | REST trigger | REST endpoint `GET /orders/{id}` |
| **Return** | `#actreturn` activity | Returns the SOAP reply or a SOAP fault (service), or a JSON body with a status code (REST API) |
| **Log** | `#log` activity | Prints each lookup to the terminal |

Both apps use the activities of the **General** category only: no connector, database or broker is needed.

## Architecture

```
  Client (curl / browser / Postman)
      |
      |  GET /orders/{id}                                  (port 9999)
      v
 +-----------------------------------------------------------+
 |  OrderAPI  (REST API)                                     |
 |    ReceiveHTTPMessage trigger                             |
 |      -> Invoke SOAP Service (getOrder)                    |
 |      -> Log -> Return 200 (order as JSON)                 |
 |    error handler: InvalidOrderId fault -> Return 400,     |
 |      OrderNotFound fault -> Return 404, other -> 502      |
 +-----------------------------------------------------------+
      |
      |  SOAP 1.1 getOrder   http://localhost:9090/orders   (OrderService.EndpointURL)
      v
 +-----------------------------------------------------------+
 |  OrderService  (SOAP web service)                         |
 |    Receive SOAP Request trigger (OrderService.wsdl)       |
 |      -> Log -> branch on orderId                          |
 |      -> Return getOrderResponse, InvalidOrderId fault,    |
 |         or OrderNotFound fault                            |
 +-----------------------------------------------------------+
```

The service knows two orders: `ORD-1001` (Acme Corporation, `SHIPPED`) and `ORD-1002` (Globex Ltd, `NEW`). It answers
the WSDL's two declared faults with HTTP 500:

| Order id | Fault | `faultcode` | `detail` | `OrderAPI` answers |
|---|---|---|---|---|
| Not `ORD-` and 4 digits, for example `12AB` | `InvalidOrderId` | `Client` (the caller sent a bad id) | `orderId`, `expectedFormat` | `400` |
| Well formed but unknown, for example `ORD-9999` | `OrderNotFound` | `Server` | `orderId`, `message` | `404` |

The service sends a fault with a **Return** activity that maps the `fault` output (`faultcode`, `faultstring` and the
declared `detail` element) instead of the `body`. On the calling side, the Invoke SOAP Service activity fails with the
fault, and the flow's error handler reads it from `$error.data.responseFault`: a branch per declared `detail` element
picks the HTTP status. In a real project, the branches of the service would be a database or ERP lookup.

## Files in This Sample

Each Flogo 3 app is a folder-based project (the folder containing `app.fgmd`).

| Path | Description |
|---|---|
| `OrderService/app.fgmd` | Service app metadata |
| `OrderService/triggers/ReceiveSOAPRequest.fgtrigger` | Receive SOAP Request trigger on port `9090`, path `/orders`, with the WSDL embedded |
| `OrderService/flows/GetOrder.fgflow` | Flow of the `getOrder` operation: Log → branch → Return reply, `InvalidOrderId` fault or `OrderNotFound` fault |
| `OrderService/specs/OrderService.wsdl` | The WSDL, for reference (the trigger holds its own copy) |
| `OrderAPI/app.fgmd` | REST API app metadata |
| `OrderAPI/app.fgprops` | App properties: `OrderService.EndpointURL` |
| `OrderAPI/triggers/ReceiveHTTPMessage.fgtrigger` | REST trigger on port `9999` |
| `OrderAPI/flows/GetOrder.fgflow` | `GET /orders/{id}`: Invoke SOAP Service → Log → Return, with an error handler that maps each fault to `400` or `404` |
| `OrderAPI/specs/OrderService.wsdl` | The same WSDL, for reference (the activity holds its own copy) |

## Prerequisites

- TIBCO Flogo 3 extension for Visual Studio Code, 3.0.3 or later (with the General category's SOAP trigger and
  activity).
- Ports `9090` and `9999` free.

## Setup & Run

### Step 1 — Open the apps in VS Code

Open this `Basic` folder in VS Code with the Flogo 3 extension. The extension detects the `OrderService` and
`OrderAPI` projects.

### Step 2 — Create & select the Local Runtime

Click the Flogo 3 icon in the VS Code menu bar → in RUNTIME EXPLORER, add a new runtime with the + button → give it a
name → Save.

### Step 3 — Build and run the SOAP service first

In the FLOGO3: WORKSPACE APPS EXPLORER, right-click `OrderService` → Run As Executable. The service is ready when
the log shows that the SOAP trigger started on port `9090`.

### Step 4 — Call the SOAP service directly

Get the WSDL that the service publishes:

```bash
curl "http://localhost:9090/orders?wsdl"
```

Call `getOrder`:

```bash
curl -X POST "http://localhost:9090/orders" \
  -H "Content-Type: text/xml; charset=utf-8" \
  -H "SOAPAction: \"http://example.com/orders/getOrder\"" \
  -d '<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ord="http://example.com/orders">
        <soapenv:Body><ord:getOrder><ord:orderId>ORD-1001</ord:orderId></ord:getOrder></soapenv:Body>
      </soapenv:Envelope>'
```

The reply holds `getOrderResponse` with the order of Acme Corporation. Send the same request with another id to see
the faults (HTTP 500):

- `12AB` → `faultcode` `soap:Client`, `faultstring` `Order id '12AB' is not valid`, and `detail` holds
  `InvalidOrderId` with `orderId` and `expectedFormat`:

  ```xml
  <soap:Fault>
    <faultcode>soap:Client</faultcode>
    <faultstring>Order id '12AB' is not valid</faultstring>
    <detail><ns1:InvalidOrderId xmlns:ns1="http://example.com/orders"><ns1:orderId>12AB</ns1:orderId>
      <ns1:expectedFormat>ORD- followed by 4 digits, for example ORD-1001</ns1:expectedFormat></ns1:InvalidOrderId></detail>
  </soap:Fault>
  ```

- `ORD-9999` → `faultcode` `soap:Server`, `faultstring` `Order ORD-9999 was not found`, and `detail` holds
  `OrderNotFound`.

### Step 5 — Build and run the REST API, then call it

Right-click `OrderAPI` → Run As Executable. Then:

```bash
curl "http://localhost:9999/orders/ORD-1001"
```

answers `200` with the order as JSON (`orderId`, `customerName`, `status`, `orderDate`, `items`, `totalAmount`,
`currency`), and

```bash
curl -i "http://localhost:9999/orders/12AB"
# 400 {"error":{"code":"InvalidOrderId","detail":{"expectedFormat":"ORD- followed by 4 digits, for example ORD-1001","orderId":"12AB"},"faultCode":"Client","reason":"Order id '12AB' is not valid"}}

curl -i "http://localhost:9999/orders/ORD-9999"
# 404 {"error":{"code":"OrderNotFound","detail":{"message":"No order with this id exists in the order system.","orderId":"ORD-9999"},"faultCode":"Server","reason":"Order ORD-9999 was not found"}}
```

Each fault becomes an HTTP error with the fault's code, reason and detail in `error`. If the SOAP service is not
running, the API answers `502`.

## App Properties Reference

**`OrderAPI`**

| Property | Default | Description |
|---|---|---|
| `OrderService.EndpointURL` | `http://localhost:9090/orders` | Address of the SOAP service; overrides the address in the WSDL |

**`OrderService`** — no app properties defined.

## Troubleshooting

- **The service logs "authentication is None: any caller who reaches port 9090 starts the flows"** — expected for this
  local sample. For a real service, set the trigger's authentication.
- **The REST API answers 502** — start `OrderService` first, and check that `OrderService.EndpointURL` points at it.
- **The SOAP service answers a fault for a well-formed request** — the trigger validates each request against the WSDL:
  check the namespace `http://example.com/orders` on `getOrder` and `orderId`.
- **Port already in use** — the service binds `9090` and the REST API `9999`; free the ports, or change them in the
  `.fgtrigger` files (and `OrderService.EndpointURL`).

## Help

For additional information, visit the [TIBCO Flogo® Extension for Visual Studio Code documentation](https://docs.tibco.com/products/tibco-flogo-extension-for-visual-studio-code-latest).
