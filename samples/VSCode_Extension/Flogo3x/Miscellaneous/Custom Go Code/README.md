# Custom Go Code — Payments API — Flogo 3

## Overview

Sometimes a flow needs business logic that you already have in Go, or that is simpler to write in code than to map:
a pricing rule, a checksum, a format check. The **Go Code** activity of **TIBCO Flogo® 3** calls an exported function of
your own Go module; the module is compiled into the app, and the function's parameters and results become the
activity's input and output fields.

This sample is a small payments REST API, `PaymentsService`, with one flow per **Module Source**, and a third flow
whose Go code uses the contexts the activity passes in (logger, deadline, tracing):

| Flow | Endpoint | Module Source | Go function |
|---|---|---|---|
| `PriceCheckout` | `GET /checkout/price?amount=120&coupon=SAVE10` | **Local**: the module lives in the project's `gocode` folder | `ApplyDiscount(amount float64, couponCode string) (finalAmount float64, discountPercent int, err error)` in `gocode/order-pricing` |
| `ValidateIBAN` | `GET /iban/{iban}` | **External**, Module Access **Public**: Go downloads the module from the Go module proxy | `Validate(iban string) (Account, error)` in the public module [`github.com/awakchau-tibco/iban-validator-go`](https://github.com/awakchau-tibco/iban-validator-go) `v1.0.0` |
| `QuoteShipping` | `GET /shipping/quote?postalCode=10115&weightKg=2.5` | **Local**, with contexts | `QuoteShipping(ctx activity.Context, goCtx context.Context, postalCode string, weightKg float64) (Quote, error)` in `gocode/order-shipping` |

| Building block | Activity / Trigger | What it shows |
|---|---|---|
| **ReceiveHTTPMessage** | REST trigger | Three REST endpoints on port `9999` |
| **Go Code** | Go Code activity | Calls a Go function; a returned `error` becomes an output field (`err`, `error`) that the flow branches on |
| **Log** | `#log` activity | Prints the request and the result |
| **Return** | `#actreturn` activity | Answers `200` with the result, `400` with the function's error, or `504` when the carrier times out |

## How the flows work

```
 GET /checkout/price?amount=..&coupon=..          GET /iban/{iban}
      |                                                |
   Log request                                      Log request
      |                                                |
   Go Code: ApplyDiscount (Local)                   Go Code: Validate (External, Public)
      |                                                |
   err == "" ? --yes--> Log -> Return 200           error == "" ? --yes--> Log -> Return 200
      |                                                |
      +--otherwise--> Log -> Return 400 {error}        +--otherwise--> Log -> Return 400 {valid: false, error}
```

A Go function that returns an `error` does not fail the activity: the error's text arrives in an output field, empty
when the call succeeded, so the flow decides what to answer.

- **Local** (`gocode/order-pricing`): the coupons `SAVE10`, `WELCOME15` and `VIP25` give 10, 15 and 25 percent; no
  coupon gives none. An unknown coupon, or an amount below 0 or above 1,000,000, is an error. The code is part of the
  project, so every build compiles the code as it is in `gocode` at that moment.
- **External, Public** (`github.com/awakchau-tibco/iban-validator-go@v1.0.0`): checks the length for the country and
  the ISO 7064 mod-97 check digits, and returns the IBAN's parts. The activity pins the exact version and its
  checksums, so every build downloads exactly that code.
- **Local, with contexts** (`gocode/order-shipping`): see the next section.

## Activity logger, contexts and tracing (`QuoteShipping`)

```
 GET /shipping/quote?postalCode=..&weightKg=..
      |
   Log request
      |
   Go Code: GetCarrierQuote (Local) <- logs through the activity's logger, tags the trace, sets a 2-second deadline
      |
   error == "" ? --yes--> Log -> Return 200 {carrier, cost, deliveryDays, quotedBy, traceId}
      |
   error has "deadline exceeded" ? --yes--> Log -> Return 504 {error}
      |
      +--otherwise--> Log -> Return 400 {error}
```

```go
func QuoteShipping(ctx activity.Context, goCtx context.Context, postalCode string, weightKg float64) (Quote, error)
```

### Rules for functions that take the contexts

| Rule | Details |
|---|---|
| Both are optional | Take `activity.Context`, `context.Context`, both or neither. |
| At most one of each | A second `activity.Context` or `context.Context` parameter makes the function not offered. |
| Any position, any name | The activity finds them by type, not by name or position. Go's convention puts them first, as `QuoteShipping` does. |
| Exact types, as parameters | `activity.Context` from `github.com/project-flogo/core/activity`, and `context.Context` (or its alias `golang.org/x/net/context.Context`). Not a pointer to them, not in a struct field, not as a result: the function is then not offered. |
| They are not input fields | The activity passes them in. The other parameters are the input fields, named as written in the code (`postalCode`, `weightKg`); an unnamed or `_` parameter is `arg` and its position in the whole list, contexts included: `func F(activity.Context, string, int)` has the input fields `arg2` and `arg3`. |
| Results | A last result of type `error` becomes an output field (`error` here, or the result's name, such as `err`). |
| Only during the call | Use neither context after the function returns, for example in a goroutine that it started: the call is over and the flow has moved on. |
| Tracing may be off | `ctx.GetTracingContext()` is `nil` when the app runs without tracing: check it before each use. |
| `go.mod` | The module requires `github.com/project-flogo/core`. The build uses the engine's version of it when that is newer. |

The same rules are written as a comment above `QuoteShipping` in `gocode/order-shipping/shipping.go`.

### What each context gives

- **`activity.Context` (`ctx`)**:
  - `ctx.Logger()` is the activity's logger. The function's lines appear in the app log with the flow's own lines,
    under the logger `flogo.general.activity.gocode`, at the app's log level (`Debugf` lines only with
    `FLOGO_LOG_LEVEL=DEBUG`).
  - `ctx.Name()` is the task's name and `ctx.ActivityHost().Name()` the flow's name. The function puts both in each
    log line and in `quotedBy` (`QuoteShipping/GetCarrierQuote`).
  - `ctx.GetTracingContext()` is the activity's span: see [Tracing](#tracing-with-gettracingcontext).
- **`context.Context` (`goCtx`)**: the flow's context. It ends when the request ends, so the function stops waiting
  then. The activity sets no deadline on it: `QuoteShipping` sets its own with `context.WithTimeout` (2 seconds) for
  the carrier's rate service. Postal codes starting with `99` stand for a remote area whose carrier answers after 3
  seconds, so the call ends with `context deadline exceeded`, and the flow answers `504`.

`activity.Context` also has `GoContext()`, but use the `context.Context` parameter instead. The activity builds that
parameter from `ctx.GoContext()`, adds the activity's tracing span to it, and cancels it when the function returns.
`ctx.GoContext()` itself can be `nil`, has no span, and stays open after the call.

### Tracing with `GetTracingContext()`

`QuoteShipping` uses the tracing context in three ways. Each use first checks that `ctx.GetTracingContext()` is not
`nil`:

```go
// Return the trace ID, so a caller can find the request in the tracing backend
if ctx.GetTracingContext() != nil {
    q.TraceID = ctx.GetTracingContext().TraceID()
}

// Inject the trace headers (traceparent) into the outgoing request, so the called service joins the trace
if ctx.GetTracingContext() != nil {
    _ = trace.GetTracer().Inject(ctx.GetTracingContext(), trace.HTTPHeaders, req)
}

// Set custom tags on the activity's span
if ctx.GetTracingContext() != nil {
    ctx.GetTracingContext().SetTag("http.status_code", resp.StatusCode)
}
```

| Call | What it does in `QuoteShipping` |
|---|---|
| `TraceID()` | Returned as `traceId`, so a caller can quote it to find the whole request in the tracing backend. `SpanID()` gives the activity's span ID the same way. |
| `trace.GetTracer().Inject(..., trace.HTTPHeaders, req)` | Adds the `traceparent` header to the request for the carrier's rate service (`trace` is `github.com/project-flogo/core/support/trace`). The function logs the header at DEBUG level. |
| `SetTag(key, value)` | Adds the custom tags `shipping.postal_code`, `shipping.weight_kg`, `http.status_code` (the carrier's answer) and `shipping.carrier` to the Go Code activity's span, and `shipping.lookup_error` when the carrier call fails. |

The function does not log the trace and span IDs itself: with tracing on, the engine starts every log line with
`[traceID: ...] [spanID: ...]`, the Go function's lines included.

With OpenTelemetry tracing, a tag's value is stored as a string, and its name gets the prefix `flogo.` with each `_`
turned into `.`: `http.status_code` appears as `flogo.http.status.code` and `shipping.postal_code` as
`flogo.shipping.postal.code`. `LogKV(...)` records nothing with OpenTelemetry tracing, so the sample uses tags only.

Tracing is off by default, so `GetTracingContext()` is `nil`, none of this runs, and `traceId` is `null`.

#### Enable tracing and see the spans

1. Start a tracing backend that receives OpenTelemetry (OTLP) on port `4317`. For a local test, Jaeger in Docker is
   enough; its UI is on port `16686`:

   ```bash
   docker run -d --name jaeger -p 16686:16686 -p 4317:4317 jaegertracing/all-in-one:1.62.0
   ```

2. Build the app once in VS Code (right-click `PaymentsService` → Build or Run As Executable): the binary is in
   `PaymentsService/bin`. Stop it if it runs, because the app reads the tracing settings when it starts.
3. Run the binary from a terminal with OpenTelemetry tracing turned on:

   PowerShell:

   ```powershell
   $env:FLOGO_OTEL_TRACE = "true"
   $env:FLOGO_OTEL_OTLP_ENDPOINT = "localhost:4317"
   .\bin\PaymentsService.exe
   ```

   bash (Linux or macOS, where the binary has no `.exe`):

   ```bash
   FLOGO_OTEL_TRACE=true FLOGO_OTEL_OTLP_ENDPOINT=localhost:4317 ./bin/PaymentsService
   ```

   | Variable | Value | Meaning |
   |---|---|---|
   | `FLOGO_OTEL_TRACE` | `true` | Turns on OpenTelemetry tracing |
   | `FLOGO_OTEL_OTLP_ENDPOINT` | `localhost:4317` | Address of the OpenTelemetry Collector or Jaeger that receives the spans |

4. Call `curl "http://localhost:9999/shipping/quote?postalCode=10115&weightKg=2.5"`. The response carries the
   `traceId`, and the Go function's log line starts with the same trace ID:

   ```
   INFO  [flogo.general.activity.gocode] - [traceID: c0ffc5f0c76540e1a463c49e2cc48604] [spanID: c12a06422bb7749d] [QuoteShipping/GetCarrierQuote] Postal code 10115, 2.50 kg: MetroParcel, 7.99, 2 days
   ```

   With `FLOGO_LOG_LEVEL=DEBUG` set as well, a line before it shows the header that the function added to the
   carrier request:

   ```
   DEBUG [flogo.general.activity.gocode] - [traceID: 567c3527...] [spanID: ca22096d...] [QuoteShipping/GetCarrierQuote] Carrier request traceparent 00-567c352707c2be6141c8bd8cb67f26c0-ca22096d5b34f253-01
   ```

5. Open `http://localhost:16686`, choose the service `PaymentsService`, and open the trace (or search for the
   `traceId`). The `GetCarrierQuote` span carries the custom tags, for example `flogo.http.status.code = 200`, next to
   the activity's own `flogo.go.function`, `flogo.go.package` and `flogo.go.module` tags.

## Files in This Sample

| Path | Description |
|---|---|
| `PaymentsService/app.fgmd` | App metadata |
| `PaymentsService/triggers/ReceiveHTTPMessage.fgtrigger` | REST trigger on port `9999` |
| `PaymentsService/flows/PriceCheckout.fgflow` | Local Go Code flow |
| `PaymentsService/flows/ValidateIBAN.fgflow` | External (Public) Go Code flow |
| `PaymentsService/flows/QuoteShipping.fgflow` | Local Go Code flow whose function uses the activity logger, `context.Context` and the tracing context |
| `PaymentsService/gocode/order-pricing/` | The Local Go module: `go.mod`, `pricing.go` and its unit test |
| `PaymentsService/gocode/order-shipping/` | The Local Go module with contexts: `go.mod`, `go.sum`, `shipping.go` (with the rules above as a comment) and its unit test |

## Prerequisites

- TIBCO Flogo 3 extension for Visual Studio Code, 3.0.3 or later (with the General category's Go Code activity).
- **Go** on the `PATH` (`go version`): the build compiles the Go functions into the app.
- Internet access to `proxy.golang.org` (or your `GOPROXY`), for the External module.
- Port `9999` free.

## Setup & Run

### Step 1 — Open the app in VS Code

Open the `PaymentsService` folder in VS Code with the Flogo 3 extension, and **trust the workspace** when VS Code asks:
the Go Code activity reads Go modules only in a trusted workspace.

### Step 2 — Look at the Go Code activities

Open `PriceCheckout` and select the `ApplyDiscount` activity: Module Source is **Local**, and the function comes from
`gocode/order-pricing`. Open `ValidateIBAN` and select its Go Code activity: Module Source is **External**, Module
Access **Public**, and Go Module and Version is `github.com/awakchau-tibco/iban-validator-go@v1.0.0`. Opening it
downloads the pinned version into your Go module cache. Open `QuoteShipping` and select its Go Code activity, `GetCarrierQuote`: its
inputs are only `postalCode` and `weightKg`, because the activity passes the two contexts in itself.

### Step 3 — Create & select the Local Runtime

Click the Flogo 3 icon in the VS Code menu bar → in RUNTIME EXPLORER, add a new runtime with the + button → give it a
name → Save.

### Step 4 — Build and Run

In the FLOGO3: WORKSPACE APPS EXPLORER, right-click `PaymentsService` → Run As Executable. The binary is produced in
the `bin` folder and the logs appear in the integrated terminal.

### Step 5 — Invoke the endpoints

```bash
curl "http://localhost:9999/checkout/price?amount=120&coupon=SAVE10"
# {"amount":120,"couponCode":"SAVE10","discountPercent":10,"finalAmount":108}

curl -i "http://localhost:9999/checkout/price?amount=120&coupon=FREE"
# 400 {"error":"coupon \"FREE\" is not valid"}

curl "http://localhost:9999/iban/DE89370400440532013000"
# {"bban":"370400440532013000","checkDigits":"89","countryCode":"DE","iban":"DE89 3704 0044 0532 0130 00","valid":true}

curl -i "http://localhost:9999/iban/DE88370400440532013000"
# 400 {"error":"IBAN check digits are wrong","valid":false}

curl "http://localhost:9999/shipping/quote?postalCode=10115&weightKg=2.5"
# {"carrier":"MetroParcel","cost":7.99,"deliveryDays":2,"postalCode":"10115","quotedBy":"QuoteShipping/GetCarrierQuote","traceId":null,"weightKg":2.5}

curl -i "http://localhost:9999/shipping/quote?postalCode=99501&weightKg=1"
# after 2 seconds: 504 {"error":"carrier lookup failed: context deadline exceeded"}

curl -i "http://localhost:9999/shipping/quote?postalCode=10115&weightKg=0"
# 400 {"error":"a postal code and a weight above 0 and up to 1000 kg are required"}
```

The Go function logs one line per call, with its input and its result, next to the flow's own lines:

```
INFO   [flogo.general.activity.gocode] -  [QuoteShipping/GetCarrierQuote] Postal code 10115, 2.50 kg: MetroParcel, 7.99, 2 days
ERROR  [flogo.general.activity.gocode] -  [QuoteShipping/GetCarrierQuote] Postal code 99501, 1.00 kg: carrier lookup failed: context deadline exceeded
WARN   [flogo.general.activity.log] -     Carrier did not answer in time: carrier lookup failed: context deadline exceeded
WARN   [flogo.general.activity.gocode] -  [QuoteShipping/GetCarrierQuote] Rejected postal code "10115", 0 kg
```

## Change the Go code

- **Local**: edit `gocode/order-pricing/pricing.go` (for example, add a coupon) and run the app again; the build
  compiles the new code. If you change a function's parameters or results, open the activity, choose the function again
  and Save, so that its fields follow the code.
- **External**: publish a new tagged version of your module, then change Go Module and Version to it (for example
  `@v1.1.0`) and Save. A published version must never change: always tag a new one.
- A module in a **private** repository works too (Module Access **Private**, with a Git token held in an app property
  of the password type); see the Go Code activity's documentation.

## Troubleshooting

- **"Module Source is required" or no function offered** — trust the workspace, and check that `go version` works in
  the VS Code terminal.
- **The External module is "not in this machine's Go module cache yet"** — open the `ValidateIBAN` activity once (it
  downloads the pinned version), then close and open the flow again.
- **Port already in use** — free port `9999`, or change it in `ReceiveHTTPMessage.fgtrigger`.

## Help

For additional information, visit the [TIBCO Flogo® Extension for Visual Studio Code documentation](https://docs.tibco.com/products/tibco-flogo-extension-for-visual-studio-code-latest).
