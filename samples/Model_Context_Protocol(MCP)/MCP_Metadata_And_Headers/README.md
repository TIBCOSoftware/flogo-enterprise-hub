# <img width="25" height="25" alt="mcp" src="https://github.com/user-attachments/assets/80bf0bb2-d116-404a-91a0-5b4f3af2e476" /> TIBCO Flogo® MCP Request Metadata & HTTP Headers — Partner Shipment Tracking Sample

## Overview

A logistics company exposes a **partner gateway** that lets customers track shipments. The gateway does not hold the data itself: it calls an internal **shipment-tracking backend** over MCP. This sample shows how the two Flogo apps pass **request metadata (`_meta`)** and **HTTP headers** along that call.

> **Requires Flogo 2.26.10 and the MCP connector 1.0.5.** These features do not exist in earlier connector versions.

```
 Partner / AI client                Gateway (port 9111)                    Backend (port 9110)
 ───────────────────   tools/call   ┌────────────────────────┐   tools/call   ┌──────────────────────┐
  _meta: correlationId ──────────▶  │ MCP Server trigger     │ ─────────────▶ │ MCP Server trigger   │
         tenant                     │  reads _meta           │  _meta (fwd)   │  requires API key    │
                                    │ MCP Client activity    │  Authorization │  reads _meta         │
                                    │  protocol version      │  X-Correlation │  sets response       │
  ◀──────────────────────────────── │  sends _meta + headers │ ◀───────────── │  headers             │
   shipment + rate-limit headers    │  reads response headers│ X-RateLimit-*  └──────────────────────┘
                                    └────────────────────────┘
```

## Features demonstrated

| # | Feature | Where |
|---|---|---|
| 1 | **MCP Protocol Version** setting | Gateway, `CallBackend` activity → *Settings → MCP Protocol Version* (bound to app property `Backend.MCP_PROTOCOL_VERSION`) |
| 2 | **`_meta`** sent with a tool call | Gateway, `CallBackend` → input `_meta` (`correlationId`, `tenant`, `source`) |
| 3 | **Custom HTTP request headers** per tool call | Gateway, `CallBackend` → input `httpHeaders` (`Authorization`, `X-Correlation-Id`, `X-Tenant-Id`) |
| 4 | **HTTP response headers read back** | Gateway, `CallBackend` → output `httpResponseHeaders` (used in `LogBackend` and `Return`) |
| 5 | **`_meta` of the request** | Backend and gateway triggers → output `_meta` (used in the `Log` and `Return` activities) |
| 6 | **Custom HTTP response headers** returned from the flow | Backend and gateway `Return` → `httpResponseHeaders` |

The backend additionally requires an **API key** (trigger *Authentication Type = API Key*). The gateway sends it as a per-call `Authorization: Bearer …` header, so the credential is applied by the flow mapping rather than the activity's Authentication Mode.

## Apps

| App | Port | Role |
|---|---|---|
| `ShipmentTrackingMCPServer.flogo` | 9110 | Backend. Tool `get_shipment_status`. API-key protected. Returns demo data for `TRK1001` (in transit) and `TRK1002` (delivered); anything else is `NOT_FOUND`. Sets `X-Correlation-Id`, `X-Request-Id`, `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-Data-Freshness`. Rate limit is 1000 for tenant `acme-logistics`, otherwise 100. |
| `PartnerGatewayMCPServer.flogo` | 9111 | Gateway. Tool `track_shipment`. No auth (add it for production — see [MCP_Server_Authentication](../MCP_Server_Authentication/)). Calls the backend and passes the correlation and rate-limit headers back to the partner. |

### App properties

| Property | App | Default | Purpose |
|---|---|---|---|
| `MCPServer.PORT` / `FlogoMcpServer.PORT` | backend / gateway | 9110 / 9111 | Listen port |
| `MCPServer.AUTH_TYPE`, `MCPServer.API_KEY` | backend | `API Key`, `partner-demo-key-2026` | **Demo key only** — replace it and keep the real value in a secret store |
| `Backend.ENDPOINT` | gateway | `http://localhost:9110/mcp` | Backend MCP URL |
| `Backend.MCP_PROTOCOL_VERSION` | gateway | `2026-07-28` | One of `2026-07-28`, `2025-11-25`, `2025-06-18`, `2025-03-26`, `2024-11-05` |
| `Backend.API_KEY` | gateway | `partner-demo-key-2026` | Key sent in the `Authorization` header |

## Run it

1. Open both `.flogo` files in VS Code with the Flogo extension **2.26.10**, or build them with `flogobuild` / the extension's *Build* command.
2. **Start the backend first, wait until it is listening, then start the gateway.** (Starting two Flogo apps at the same instant on one machine can corrupt the shared local license storage and make both fail to start.)
3. Run `./test.sh` (needs `curl` only).

```bash
./test.sh            # runs all scenarios against localhost:9110 / 9111
```

Expected for `TRK1001` with `tenant=acme-logistics`:

```
X-Correlation-Id: corr-123          ← gateway reflects the _meta correlationId
X-Backend-Request-Id: bk-corr-123   ← read back from the backend's X-Request-Id
X-RateLimit-Limit: 1000             ← backend header, passed on by the gateway
X-RateLimit-Remaining: 987
{"carrier":"Northwind Freight", ... "status":"IN_TRANSIT","trackingNumber":"TRK1001"}
```

Calling the backend directly **without** the key returns `401`.

To try another protocol version without opening the app, override the property at start-up, e.g. `FLOGO_APP_PROPS_ENV=auto Backend.MCP_PROTOCOL_VERSION=2025-06-18 ./PartnerGatewayMCPServer` (set the variable with `env`, since the name contains a dot). An unsupported value stops the app at start-up with the list of allowed versions.

## Things to know

- **Reserved headers.** `Mcp-*` headers and transport headers (`Host`, `Content-Length`, …) cannot be set from the flow on requests; `Mcp-*` and `Access-Control-*` cannot be set on responses.
- **`Authorization` mapped in `httpHeaders`** replaces the value from the activity's Authentication Mode, and is also used for the session handshake.
- **Response headers must be set before anything is streamed.** If the flow has already sent a log message, an elicitation request or a sampling request to the client, response headers can no longer be sent.
- **Redirects.** The client refuses to follow a redirect to a different origin, so a header such as `Authorization` is never forwarded to another host.
- **`_meta` is needed by this demo.** The gateway logs and forwards `_meta.correlationId`; a call without `_meta` fails in the `LogIncoming` activity. Production flows should default missing values.
- **Tracing.** When tracing is enabled the client adds a `traceparent` header automatically.

## Files

| File | Description |
|---|---|
| `ShipmentTrackingMCPServer.flogo` | Backend MCP server |
| `PartnerGatewayMCPServer.flogo` | Gateway: MCP server + MCP client |
| `test.sh` | curl-based demo and smoke test |
