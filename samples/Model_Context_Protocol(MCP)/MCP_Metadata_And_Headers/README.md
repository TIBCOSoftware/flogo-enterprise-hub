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

The backend additionally requires an **API key** (trigger *Authentication Type = API Key*). The `CallBackend` activity is configured with Authentication Mode **Static Token** bound to the `Backend.API_KEY` app property, and the flow also maps the same key into the per-call `Authorization: Bearer …` header (see *Design time vs. runtime* below).

## Apps

| App | Port | Role |
|---|---|---|
| `ShipmentTrackingMCPServer.flogo` | 9110 | Backend. Tool `get_shipment_status`. API-key protected. Returns demo data for `TRK1001` (in transit) and `TRK1002` (delivered); anything else is `NOT_FOUND`. Sets `X-Correlation-Id`, `X-Request-Id`, `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-Data-Freshness`. Rate limit is 1000 for tenant `acme-logistics`, otherwise 100. |
| `PartnerGatewayMCPServer.flogo` | 9111 | Gateway. Tool `track_shipment`. Its own MCP Server trigger has no auth (add it for production — see [MCP_Server_Authentication](../MCP_Server_Authentication/)). Calls the backend and passes the correlation and rate-limit headers back to the partner. |

### App properties

| Property | App | Default | Purpose |
|---|---|---|---|
| `MCPServer.PORT` / `FlogoMcpServer.PORT` | backend / gateway | 9110 / 9111 | Listen port |
| `MCPServer.AUTH_TYPE`, `MCPServer.API_KEY` | backend | `API Key`, `partner-demo-key-2026` | **Demo key only.** Password-type property; replace it with your own key |
| `Backend.ENDPOINT` | gateway | `http://localhost:9110/mcp` | Backend MCP URL |
| `Backend.MCP_PROTOCOL_VERSION` | gateway | `2026-07-28` | One of `2026-07-28`, `2025-11-25`, `2025-06-18`, `2025-03-26`, `2024-11-05` |
| `Backend.API_KEY` | gateway | `partner-demo-key-2026` | Password-type property. Key used by the Static Token auth mode and sent in the `Authorization` header. Must match the backend's `MCPServer.API_KEY` |

## Design time vs. runtime

The MCP Client activity needs a **valid connection while you design**: the studio connects to the backend to list its tools and load the tool's input arguments and output schema (the `toolArguments` and `result` schemas on `CallBackend`). Because the backend requires an API key, the activity is set to Authentication Mode **Static Token** with the token bound to `Backend.API_KEY`, so the designer can authenticate against a running `ShipmentTrackingMCPServer`.

At runtime the flow additionally maps `Authorization: Bearer <Backend.API_KEY>` in the `httpHeaders` input. A mapped `Authorization` header takes precedence over the Authentication Mode, so here both carry the same key; the mapping shows how a per-call header is supplied from the flow (for example to use a different credential per tenant).

To redesign the gateway: start the backend first, check that the app properties `Backend.ENDPOINT` and `Backend.API_KEY` point at it with the right key, then reload the tool in the `CallBackend` activity.

**API keys are password-type app properties.** `MCPServer.API_KEY` (backend) and `Backend.API_KEY` (gateway) are shown as password fields in the app properties; type your own key there (use the eye icon to check what you entered). Both must hold the same value.

## Prerequisites

- TIBCO Flogo® **2.26.10** or later with the MCP connector **1.0.5** (verified on builds 2.26.10-3892 and 2.26.10-HF1-3943)
- `curl` for `test.sh`; an MCP-capable client (for example GitHub Copilot in VS Code or Claude Desktop) if you want to try it interactively

## Run it

1. Import `ShipmentTrackingMCPServer.flogo` and `PartnerGatewayMCPServer.flogo` into VS Code with the Flogo extension, or build them with `flogobuild` / the extension's *Build* command.
2. **Start the backend first and wait until it listens on 9110, then start the gateway (9111).** Starting two Flogo apps at the same instant on one machine can corrupt the shared local license storage and make both fail to start.
3. Run the smoke test from this folder:

```bash
./test.sh            # three gateway calls, backend without key (401), backend with key
```

`test.sh` exits non-zero if any scenario fails. Environment overrides: `GW`, `BE`, `KEY`.

To use it from an MCP client, connect to the **gateway** (port 9111), not the backend. For VS Code (`mcp.json`):

```json
{
  "servers": {
    "PartnerGateway": { "type": "http", "url": "http://localhost:9111/mcp" }
  }
}
```

Most MCP clients do not send `_meta` with tool calls, and this demo's gateway needs it (see *Things to know*), so use `test.sh` or `curl` for the metadata scenarios.

Expected for `TRK1001` with `tenant=acme-logistics`:

```
X-Correlation-Id: corr-123          ← gateway reflects the _meta correlationId
X-Backend-Request-Id: bk-corr-123   ← read back from the backend's X-Request-Id
X-RateLimit-Limit: 1000             ← backend header, passed on by the gateway
X-RateLimit-Remaining: 987
{"carrier":"Northwind Freight", ... "status":"IN_TRANSIT","trackingNumber":"TRK1001"}
```

Calling the backend directly **without** the key returns `401`.

To try another protocol version or backend URL without opening the app, override the app properties at start-up. Property names contain a dot, so set them with `env`:

```bash
env FLOGO_APP_PROPS_ENV=auto "Backend.MCP_PROTOCOL_VERSION=2025-06-18" ./PartnerGatewayMCPServer
```

An unsupported value stops the app at start-up and lists the allowed versions.

### What goes over the wire

Verified with a logging proxy placed between the gateway and the backend (`Backend.ENDPOINT` overridden): with the protocol version set to `2025-06-18`, the gateway sends `initialize` with `protocolVersion: 2025-06-18`, then every later request carries `Mcp-Protocol-Version: 2025-06-18`. The `tools/call` request carries `_meta` `{correlationId, tenant, source: "partner-gateway"}` and the headers `Authorization: Bearer <key>`, `X-Correlation-Id` and `X-Tenant-Id`. (This check was done with the activity's Authentication Mode set to None, before Static Token was added for design time.)

## Things to know

- **Reserved headers.** `Mcp-*` headers and transport headers (`Host`, `Content-Length`, …) cannot be set from the flow on requests; `Mcp-*` and `Access-Control-*` cannot be set on responses.
- **`Authorization` mapped in `httpHeaders`** replaces the value from the activity's Authentication Mode, and is also used for the session handshake. This sample sets both to the same key.
- **Response headers must be set before anything is streamed.** If the flow has already sent a log message, an elicitation request or a sampling request to the client, response headers can no longer be sent.
- **Redirects.** The client refuses to follow a redirect to a different origin, so a header such as `Authorization` is never forwarded to another host.
- **Typed result.** The tool returns `structuredContent` (with an output schema). The text content of the result is the same JSON serialized as a string, so text-only clients still get the shipment data.
- **`_meta` is needed by this demo.** The gateway logs and forwards `_meta.correlationId`; a call without `_meta` fails in the `LogIncoming` activity. Production flows should default missing values.
- **Tracing.** When tracing is enabled the client adds a `traceparent` header automatically.

## Files

| File | Description |
|---|---|
| `ShipmentTrackingMCPServer.flogo` | Backend MCP server |
| `PartnerGatewayMCPServer.flogo` | Gateway: MCP server + MCP client |
| `test.sh` | curl-based demo and smoke test |
