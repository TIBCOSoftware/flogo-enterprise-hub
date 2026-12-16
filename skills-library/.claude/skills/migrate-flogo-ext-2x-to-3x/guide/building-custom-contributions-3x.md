# Building custom contributions for Flogo 3.x

This guide shows how to build, compile, package and load your own Flogo 3.x **contributions**: activities, triggers and connectors. If you already have 2.x contributions, read [Migrating from 2.x](#9-migrating-from-2x) first. An AI skill in this folder can do most of the work for you.

## Contents

1. [What a contribution is](#1-what-a-contribution-is)
2. [Prerequisites](#2-prerequisites)
3. [Project layout](#3-project-layout)
4. [Descriptors](#4-descriptors)
5. [Runtime code (Go)](#5-runtime-code-go)
6. [Design-time UI (TypeScript, optional)](#6-design-time-ui-typescript-optional)
7. [Build and package](#7-build-and-package)
8. [Load it in the VS Code extension](#8-load-it-in-the-vs-code-extension)
9. [Migrating from 2.x](#9-migrating-from-2x)
10. [Troubleshooting](#10-troubleshooting)

## 1. What a contribution is

Each contribution has up to three parts:

| Part | File | Used by | Required |
|---|---|---|---|
| Descriptor | `activity.json`, `trigger.json` or `connector.json` | Designer and runtime: name, fields, types, Go package | Yes |
| Runtime code | `*.go` | The app at runtime; compiled into the app binary | Yes, for activities and triggers |
| Design-time UI | `*.module.ts`, compiled to `*.module.js` | The designer: dynamic dropdowns, field visibility, validation, connection tests | No |

Contributions are grouped by **category**, which is the folder and palette group they appear under (for example `Acme`). A category can hold any number of activities, triggers and connectors. They all share one Go module.

What changed from 2.x:

- **Go:** the runtime API is `github.com/project-flogo/core`. Code written for `github.com/TIBCOSoftware/flogo-lib` doesn't run on 3.x.
- **UI:** Angular modules (`NgModule`, `@Injectable`, `wi-studio`) are gone. A UI file is a plain ES module whose `export default` is a class. You compile and bundle it yourself, with Vite, before loading it.
- **Services:** the class receives services such as connections, HTTP proxying and app configuration from a context object. It no longer uses static utility classes.

## 2. Prerequisites

| Tool | Version | Needed for |
|---|---|---|
| Go | 1.25 or later | Runtime code and app builds. The VS Code extension checks for it before building an app |
| Node.js | 20.19 or later (required by Vite 7) | Compiling the UI |
| pnpm | 8 or later | Installing UI dependencies |
| Flogo VS Code extension | 3.x | Designing, building and running apps |

The UI compiles against `@tibcosoftware/flogo-contrib-sdk` and `@tibcosoftware/flogo-core-sdk`.

> **Package access.** The SDK packages are public on GitHub Packages (`https://npm.pkg.github.com`). GitHub's npm registry still requires a token for every install, so create a personal access token with the `read:packages` scope and supply it as `NPM_AUTH_TOKEN` (see [§7](#7-build-and-package)). External developers need nothing else. TIBCO-internal developers must also authorize the token for the TIBCOSoftware organization's SSO (GitHub → Settings → Developer settings → Tokens → Configure SSO). Without that, installs fail with `403 … SAML enforcement`. Contributions **without** a UI (descriptor + Go only) need no npm access at all.

## 3. Project layout

```
flogo-acme/                      # your repository
├── package.json                 # UI build (only if you have *.module.ts files)
├── tsconfig.json
├── vite.config.mjs
├── .npmrc
├── Makefile                     # optional
└── src/app/Acme/                # one folder per category
    ├── contribution.json        # category descriptor
    ├── go.mod / go.sum          # one Go module for the category
    ├── activity/
    │   └── greet/
    │       ├── activity.json
    │       ├── activity.go
    │       ├── metadata.go
    │       ├── activity_test.go
    │       ├── activity.module.ts   # optional UI
    │       └── icons/               # optional
    ├── trigger/
    │   └── ticker/
    │       ├── trigger.json
    │       ├── trigger.go
    │       ├── metadata.go
    │       └── trigger_test.go
    └── connector/
        └── acmeconn/
            ├── connector.json
            ├── connection.go
            └── connector.module.ts
```

Rules:

- **One UI file per contribution, at most.** It must end in `.module.ts` and sit next to its descriptor. The designer loads the first `*.module.js` it finds in that folder.
- **The Go module path plus the folder path must equal each descriptor's `ref`.** With `module github.com/acme/flogo-acme/src/app/Acme` in `go.mod`, the activity in `activity/greet` has `"ref": "github.com/acme/flogo-acme/src/app/Acme/activity/greet"`.
- **Ignored folders:** the designer skips folders whose names start with `.` or `_`.

The examples in this guide come from a complete sample category (`Acme`, with the `greet` activity and the `ticker` trigger). Its Go code builds and its tests pass against `project-flogo/core` v1.6.25, and its UI compiles with SDK 3.0.60 (`^3.0.0`).

## 4. Descriptors

### 4.1 Category: `contribution.json`

```json
{
  "name": "Acme Flogo Extension",
  "version": "1.0.0",
  "tag": "1.0.0",
  "category": "Acme",
  "author": "Acme Inc."
}
```

- `version` and `tag` are **both required** by the app builder. Without them it can't load the contribution metadata, and the build fails with `Error parsing build output`. `tag` identifies the exact build; use the version, or the version plus a build suffix (e.g. `1.0.0-b01`). The app log prints `<name>:<tag>` at startup.
- `category` must match `display.category` in every descriptor of the category. The designer can load a category without `contribution.json` (it uses the folder name), but the app builder reads `version` and `tag` from this file, so always include it.
- Optional `compatibility.refs`: a list of `{ "oldref": "...", "newref": "..." }`. Use it if you moved a contribution to a new Go path. Apps that use the old `ref` are updated when they're imported.

### 4.2 Activity: `activity.json`

```json
{
  "name": "acme-greet",
  "title": "Greet",
  "type": "flogo:activity",
  "version": "1.0.0",
  "author": "Acme Inc.",
  "ref": "github.com/acme/flogo-acme/src/app/Acme/activity/greet",
  "display": {
    "category": "Acme",
    "visible": true,
    "description": "Builds a greeting"
  },
  "inputs": [
    {
      "name": "style",
      "type": "string",
      "required": true,
      "allowed": ["formal", "casual"],
      "value": "casual",
      "display": {
        "name": "Style",
        "type": "dropdown",
        "selection": "single"
      }
    },
    {
      "name": "name",
      "type": "string",
      "required": true
    },
    {
      "name": "times",
      "type": "integer",
      "value": 1
    }
  ],
  "outputs": [
    {
      "name": "message",
      "type": "string"
    }
  ]
}
```

| Field | Meaning |
|---|---|
| `type` | `flogo:activity`, `flogo:trigger`, `flogo:connector` or `flogo:function` |
| `ref` | The Go package path. Never change it after release, because apps store it (see `compatibility.refs`) |
| `display.category` | The palette group. Must match `contribution.json` |
| `display.smallIcon` / `largeIcon` | Paths to icons relative to the descriptor, e.g. `icons/greet.svg` |
| `inputs` / `outputs` | Fields shown on the activity's Input and Output tabs |
| `name` of a field | **The persisted key.** Renaming it breaks existing apps |
| `type` of a field | `string`, `integer`, `long`, `double`, `boolean`, `object`, `complex_object`, `array`, `params`, `any`, or `connection` for a connection picker |
| `value` | The default value |
| `required` | The designer marks the field as mandatory |
| `allowed` | A fixed list of values, shown as a dropdown with `display.type: "dropdown"` |

### 4.3 Trigger: `trigger.json`

A trigger has three field sections:

- `settings`: one set per trigger instance;
- `handler.settings`: one set per flow that uses the trigger;
- `output`: the data passed into the flow.

Add `reply` if the flow can answer back.

```json
{
  "name": "acme-ticker",
  "title": "Ticker",
  "type": "flogo:trigger",
  "version": "1.0.0",
  "author": "Acme Inc.",
  "ref": "github.com/acme/flogo-acme/src/app/Acme/trigger/ticker",
  "display": {
    "category": "Acme",
    "visible": true,
    "description": "Starts a flow at a fixed interval"
  },
  "settings": [],
  "handler": {
    "settings": [
      {
        "name": "intervalMs",
        "type": "integer",
        "required": true,
        "value": 1000,
        "display": { "name": "Interval (ms)" }
      }
    ]
  },
  "output": [
    { "name": "count", "type": "integer" }
  ],
  "reply": []
}
```

### 4.4 Connector: `connector.json`

A connector describes a reusable connection: credentials, endpoints and certificates. Activities and triggers pick it with a field of `"type": "connection"`. Its `settings` are the connection fields. Its optional `actions` list adds buttons to the connection dialog, which the UI's `action()` method handles; for example, `[{ "name": "Save" }]` renders the Save button. The connection's Go code (`connection.go`) implements a connection manager from `github.com/project-flogo/core/support/connection`.

## 5. Runtime code (Go)

### 5.1 Go module

```
module github.com/acme/flogo-acme/src/app/Acme

go 1.25

require github.com/project-flogo/core v1.6.25
```

Run `go mod tidy` in `src/app/Acme` after adding imports.

### 5.2 Metadata structs: `metadata.go`

One struct per descriptor section. The struct names have fixed meanings: `Settings`, `Input` and `Output` for activities, plus `HandlerSettings` and `Reply` for triggers. Each `md` tag is the **exact** descriptor field name. Add `,required` where the descriptor says `"required": true`.

```go
package greet

// Input mirrors the "inputs" section of activity.json. Each md tag is the exact descriptor name.
type Input struct {
	Style string `md:"style,required"`
	Name  string `md:"name,required"`
	Times int    `md:"times"`
}

// Output mirrors the "outputs" section of activity.json.
type Output struct {
	Message string `md:"message"`
}
```

Descriptor types map to Go types like this:

| Descriptor `type` | Go type | Conversion |
|---|---|---|
| `string` | `string` | `coerce.ToString` |
| `integer` | `int` | `coerce.ToInt` |
| `long` | `int64` | `coerce.ToInt64` |
| `double` / `number` | `float64` | `coerce.ToFloat64` |
| `boolean` | `bool` | `coerce.ToBool` |
| `object` | `map[string]interface{}` | `coerce.ToObject` |
| `array` | `[]interface{}` | `coerce.ToArray` |
| `params` | `map[string]string` | `coerce.ToParams` |
| `complex_object`, `any` | `interface{}` | none |

### 5.3 Activity: `activity.go`

```go
package greet

import (
	"fmt"
	"strings"

	"github.com/project-flogo/core/activity"
	"github.com/project-flogo/core/data/coerce"
)

var activityMd = activity.ToMetadata(&Input{}, &Output{})

func init() {
	_ = activity.Register(&Activity{})
}

// Activity builds a greeting from its inputs.
type Activity struct{}

// Metadata returns the activity's metadata.
func (a *Activity) Metadata() *activity.Metadata {
	return activityMd
}

// Eval runs the activity.
func (a *Activity) Eval(ctx activity.Context) (done bool, err error) {
	style, err := coerce.ToString(ctx.GetInput("style"))
	if err != nil {
		return false, err
	}
	name, err := coerce.ToString(ctx.GetInput("name"))
	if err != nil {
		return false, err
	}
	times, err := coerce.ToInt(ctx.GetInput("times"))
	if err != nil {
		return false, err
	}
	if times < 1 {
		times = 1
	}

	greeting := "Hi"
	if style == "formal" {
		greeting = "Good day"
	}
	message := strings.TrimSpace(strings.Repeat(fmt.Sprintf("%s, %s! ", greeting, name), times))
	ctx.Logger().Debugf("greet: %s", message)

	err = ctx.SetOutput("message", message)
	if err != nil {
		return false, err
	}
	return true, nil
}
```

Things to know:

- **Registration.** `activity.Register(&Activity{})` with no factory makes **one shared instance** for all flows, so any fields on the struct are shared. If each use needs its own instance, for example because the activity has `settings` that are read once, register a factory instead: `activity.Register(&Activity{}, New)` with `func New(ctx activity.InitContext) (activity.Activity, error)`. Read `ctx.Settings()` there.
- **Convert every input.** Core converts only constant values to the declared type. A value mapped from an expression arrives as whatever the expression produced; numbers, for example, arrive as `float64`. A bare type assertion such as `ctx.GetInput("times").(int)` can panic. Use `coerce.To*`, or read all inputs at once with `ctx.GetInputObject(&Input{})`.
- **Return errors.** `SetOutput` returns an error. Return it, along with any other error, from `Eval`.
- **Logging.** Use `ctx.Logger()`, or a package logger: `log.ChildLogger(log.RootLogger(), "acme-greet")` from `github.com/project-flogo/core/support/log`.

### 5.4 Trigger: `trigger.go`

```go
package ticker

import (
	"context"
	"fmt"
	"time"

	"github.com/project-flogo/core/data/coerce"
	"github.com/project-flogo/core/support/log"
	"github.com/project-flogo/core/trigger"
)

var triggerMd = trigger.NewMetadata(&HandlerSettings{}, &Output{})

func init() {
	_ = trigger.Register(&Trigger{}, &Factory{})
}

// Factory creates ticker triggers.
type Factory struct{}

// New creates a trigger for one trigger config in the app.
func (f *Factory) New(config *trigger.Config) (trigger.Trigger, error) {
	return &Trigger{}, nil
}

// Metadata returns the trigger's metadata.
func (f *Factory) Metadata() *trigger.Metadata {
	return triggerMd
}

// Trigger starts a flow every intervalMs milliseconds.
type Trigger struct {
	handlers []trigger.Handler
	logger   log.Logger
	stop     chan struct{}
}

// Initialize reads the handlers (one per flow that uses this trigger).
func (t *Trigger) Initialize(ctx trigger.InitContext) error {
	t.handlers = ctx.GetHandlers()
	t.logger = ctx.Logger()
	return nil
}

// Start starts one ticker per handler.
func (t *Trigger) Start() error {
	// Validate every interval before starting any worker: time.NewTicker panics
	// on a zero or negative duration, which would crash the whole app.
	intervals := make([]time.Duration, len(t.handlers))
	for i, h := range t.handlers {
		ms, err := coerce.ToInt(h.Settings()["intervalMs"])
		if err != nil {
			return err
		}
		if ms <= 0 {
			return fmt.Errorf("intervalMs must be greater than 0, got %d", ms)
		}
		intervals[i] = time.Duration(ms) * time.Millisecond
	}

	t.stop = make(chan struct{})
	for i, h := range t.handlers {
		go t.run(h, intervals[i])
	}
	return nil
}

// Stop stops all tickers.
func (t *Trigger) Stop() error {
	close(t.stop)
	return nil
}

func (t *Trigger) run(h trigger.Handler, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	count := 0
	for {
		select {
		case <-t.stop:
			return
		case <-ticker.C:
			count++
			if _, err := h.Handle(context.Background(), map[string]interface{}{"count": count}); err != nil {
				t.logger.Errorf("ticker: %v", err)
			}
		}
	}
}
```

Things to know:

- **Trigger data.** Pass `Handle` a `map[string]interface{}` whose keys are the `output` names. A plain struct is rejected with "unsupported trigger data"; a struct only works if it implements `ToMap()`.
- **Handler settings.** Read them with `coerce.To*(h.Settings()["name"])`. `$env` and `$property` references are already resolved by then.
- **Start and Stop.** `Start` must not block, so run listeners in goroutines. `Stop` must release them.

### 5.5 Tests

`github.com/project-flogo/core/support/test` provides contexts for unit tests:

```go
// activity_test.go
func TestEval(t *testing.T) {
	act := &Activity{}
	tc := test.NewActivityContext(act.Metadata())
	tc.SetInput("style", "formal")
	tc.SetInput("name", "Ada")
	tc.SetInput("times", 2.0) // a mapped number arrives as float64; coerce handles it

	done, err := act.Eval(tc)
	assert.True(t, done)
	assert.Nil(t, err)
	assert.Equal(t, "Good day, Ada! Good day, Ada!", tc.GetOutput("message"))
}
```

```go
// trigger_test.go
const testConfig = `{
  "id": "ticker",
  "ref": "github.com/acme/flogo-acme/src/app/Acme/trigger/ticker",
  "handlers": [{ "settings": { "intervalMs": 20 }, "action": { "id": "dummy" } }]
}`

func TestTicker(t *testing.T) {
	config := &trigger.Config{}
	assert.Nil(t, json.Unmarshal([]byte(testConfig), config))

	var runs int32
	actions := map[string]action.Action{"dummy": test.NewDummyAction(func() {
		atomic.AddInt32(&runs, 1)
	})}

	trg, err := test.InitTrigger(&Factory{}, config, actions)
	assert.Nil(t, err)
	assert.Nil(t, trg.Start())
	time.Sleep(100 * time.Millisecond)
	assert.Nil(t, trg.Stop())
	assert.True(t, atomic.LoadInt32(&runs) >= 2)
}
```

Run them with `cd src/app/Acme && go vet ./... && go test ./...`.

## 6. Design-time UI (TypeScript, optional)

Skip this section if the descriptor alone is enough. Without a `*.module.js`, the designer renders the contribution from its descriptor.

### 6.1 The module file

`activity/greet/activity.module.ts`:

```ts
import { Observable } from "rxjs";
import { IActivityContribution } from "@tibcosoftware/flogo-core-sdk";
import { WiServiceHandlerContribution, IValidationResult, ValidationResult } from "@tibcosoftware/flogo-contrib-sdk";

export default class GreetActivityContribution extends WiServiceHandlerContribution<IActivityContribution> {
  constructor() {
    super();
  }

  // Supplies field values, e.g. dropdown entries or a schema. null = use the descriptor.
  value = (fieldName: string, context: IActivityContribution): Observable<any> | any => {
    return null;
  }

  // Shows, hides or flags fields. null = no change.
  validate = (fieldName: string, context: IActivityContribution): Observable<IValidationResult> | IValidationResult => {
    if (fieldName === "times") {
      const style = context.getField("style");
      return ValidationResult.newValidationResult().setVisible(!!style && style.value === "casual");
    }
    if (fieldName === "name") {
      const name = context.getField("name");
      if (name && typeof name.value === "string" && name.value.length > 50) {
        return ValidationResult.newValidationResult().setError("ACME-1001", "Name must be 50 characters or fewer");
      }
    }
    return null;
  }
}
```

The rules:

- **Export the class as `export default`.** It extends `WiServiceHandlerContribution<T>`, where `T` is `IActivityContribution`, `ITriggerContribution` or `IConnectorContribution`.
- **Constructor.** The designer constructs the class with a `ServiceContributionContext`. Take it as a parameter if you need services, and always call `super()` with no arguments.
- **Methods:**
  - `value(fieldName, context)` returns a value, an `Observable` of one, or `null`.
  - `validate(fieldName, context)` returns a `ValidationResult` (`setVisible`, `setReadOnly`, `setValid`, `setError`), an `Observable` of one, or `null`. `setError(code, message)` shows only the message under the field (and only the field's first error); the code isn't displayed, so put everything the user needs in the message.
  - Connectors also implement `action(actionName, context)` for the buttons in `connector.json`.
- **Imports.** At runtime the designer supplies only `@tibcosoftware/flogo-contrib-sdk`, `@tibcosoftware/flogo-core-sdk`, `rxjs`, `rxjs/operators` and `lodash`. Anything else, such as a vendor SDK, is bundled into your output by Vite. Use `lodash-es` named imports in source.
- **RxJS 6 style.** Use `pipe(map(...), catchError(...))` and `new Observable<any>(observer => ...)`. Avoid `Observable.create`, and return Observables instead of subscribing inside handlers.

### 6.2 Services from the context

```ts
import { map } from "rxjs/operators";
import { IConnectorContribution } from "@tibcosoftware/flogo-core-sdk";
import { ServiceContributionContext, ConnectionService, getUniqueId } from "@tibcosoftware/flogo-contrib-sdk";

  private connectionService: ConnectionService;

  constructor(context: ServiceContributionContext) {
    super();
    this.connectionService = context.connectionService;
  }

  // inside value(): list "Acme" connections for a field of "type": "connection"
  return this.connectionService.getConnections("Acme").pipe(
    map((connections: IConnectorContribution[]) =>
      connections.map(conn => ({ unique_id: getUniqueId(conn), name: conn.name }))
    )
  );
```

| Service | Use it for |
|---|---|
| `context.connectionService` | `getConnections(category)` and `getConnection(id)` |
| `context.proxyCorsFactory` | HTTP calls from the designer to external endpoints, such as fetching dropdown values or testing a connection |
| `context.configurationService` | `getAppConfig()` (app properties) and `getEnvironment()` |
| `context.modelService` / `appModelService` | Reading the current flow or app, e.g. the triggers linked to a flow |

## 7. Build and package

### 7.1 UI build files (repository root)

`package.json`:

```json
{
  "name": "flogo-acme",
  "version": "1.0.0",
  "private": true,
  "scripts": {
    "typecheck": "tsc -p tsconfig.json --noEmit",
    "compile": "vite build --mode development",
    "clean": "rm -rf dist"
  },
  "dependencies": {
    "@tibcosoftware/flogo-contrib-sdk": "^3.0.0",
    "@tibcosoftware/flogo-core-sdk": "^3.0.0",
    "lodash-es": "^4.18.1",
    "rxjs": "6.5.3",
    "tslib": "^2.8.1"
  },
  "devDependencies": {
    "glob": "11.1.0",
    "typescript": "~5.4.5",
    "vite": "7.3.7",
    "vite-plugin-checker": "^0.11.0"
  },
  "packageManager": "pnpm@8.15.9"
}
```

`.npmrc`. It holds only the registry and reads the token from the environment, so **never write a token into this file**:

```
//npm.pkg.github.com/:_authToken=${NPM_AUTH_TOKEN}
@tibcosoftware:registry=https://npm.pkg.github.com
```

`tsconfig.json` and `vite.config.mjs`: copy them from this skill's [`templates/`](../templates/) folder and replace `{{CATEGORY}}` with your category. The Vite config does three things:

- it builds every `src/app/<Category>/**/*.ts` file as an ES module into `dist/`, keeping the folder structure;
- it keeps `@tibcosoftware/*` and `rxjs` external, because the designer supplies them;
- it rejects `lodash` and deep `rxjs/...` imports.

### 7.2 Compile

```bash
export NPM_AUTH_TOKEN=...      # read:packages scope (internal users: also SSO-authorize it)
pnpm install
pnpm typecheck                 # tsc --noEmit
pnpm compile                   # writes dist/activity/greet/activity.module.js, ...
(cd src/app/Acme && go vet ./... && go test ./...)
```

`pnpm compile` empties `dist/` first. If a large bundled library is split into a shared chunk next to the module files, that chunk must ship with them.

### 7.3 Package

A packaged category is a folder that holds the source tree **with each `*.module.ts` replaced by its compiled `*.module.js`**. Copy everything except the TypeScript sources into `dist/`, after compiling:

```bash
# macOS / Linux
rsync -a --exclude='*.ts' src/app/Acme/ dist/
```

```powershell
# Windows (PowerShell)
robocopy src\app\Acme dist /E /XF *.ts
```

Result for the sample:

```
dist/
├── contribution.json
├── go.mod
├── go.sum
├── activity/greet/
│   ├── activity.json
│   ├── activity.go
│   ├── metadata.go
│   ├── activity_test.go
│   ├── activity.module.js
│   └── activity.module.js.map
└── trigger/ticker/
    ├── trigger.json
    ├── trigger.go
    ├── metadata.go
    └── trigger_test.go
```

Check before you share the folder: test fixtures, sample credentials and `.env` files are copied too. Exclude anything that must not ship.

To distribute it, zip the folder as `Acme/` (the category name) and have users extract it into their extensions folder.

## 8. Load it in the VS Code extension

1. **Choose an extensions folder,** for example `~/flogo-extensions`. Copy the packaged category into it **under its category name**: `~/flogo-extensions/Acme/` (the contents of `dist/`). The folder can hold many categories.
2. **Point the extension at it.** In VS Code settings, set **`flogo3.extensions.local`** to the folder's path (`~/flogo-extensions`, not `.../Acme`).
3. **Load it.** The extension watches the folder and syncs on changes. To force a reload, run **flogo3: Sync Flogo extensions** (`flogo3.sync-flogo-contribs`) from the Command Palette.
4. **Use it.** Open or create an app. The contributions appear in the palette under their `display.category`.
5. **Build or run the app.** The extension compiles the Go code into the app, so Go must be installed. When a `go.mod` sits next to a descriptor, its module path is used instead of the descriptor's `ref`. Otherwise the `ref` is used, which is why the `ref` must match the Go module path ([§3](#3-project-layout)). The builder links your category into the app with a `replace <module path> => <your Acme folder>` directive, so the folder must contain `go.mod` and `go.sum`. The first build downloads all Go dependencies and can take several minutes; later builds reuse the Go module cache. At startup, the app log lists the contributions it was built with, e.g. `This app is built with contributions [Acme Flogo Extension:1.0.0, ...]`.

To iterate on the UI, run `pnpm compile` (or `pnpm exec vite build --mode development --watch`) and copy the new `*.module.js` files into the extensions folder. The extension picks up `.json` and `.js` changes automatically.

> Downloading extensions from a runtime (**Download Extensions**) writes into the same folder and may overwrite your local copies. Keep your sources elsewhere.

## 9. Migrating from 2.x

A 2.x contribution has some or all of the following:

- Angular UI files: `activity.ts` and an `NgModule` in `*.module.ts`, `wi-studio` imports, `rxjs/add/operator/...`;
- Gulp or Babel build files;
- Go code importing `github.com/TIBCOSoftware/flogo-lib`.

### With the AI skill (recommended)

This folder contains an AI-agent skill, `migrate-flogo-ext-2x-to-3x`, that migrates a full repository or standalone contribution folders. Point your coding agent at [`../SKILL.md`](../SKILL.md) and the folder or repository to migrate. The skill:

- backs up the original and migrates the UI in place;
- replaces the build tooling with the files from [§7](#7-build-and-package);
- keeps descriptors and field names unchanged;
- optionally ports `flogo-lib` Go code to `project-flogo/core` and updates the core module;
- verifies each step: typecheck, compile, Go vet/build/test against the original, and a literal-preservation check;
- reports anything it couldn't migrate.

### By hand

| 2.x | 3.x |
|---|---|
| `activity.ts` + `NgModule` in `activity.module.ts` | One `activity.module.ts` whose `export default` is the handler class ([§6.1](#61-the-module-file)) |
| `@Injectable()`, `@WiContrib({})`, `@angular/*` | Remove |
| `wi-studio/app/contrib/wi-contrib` | `@tibcosoftware/flogo-contrib-sdk` (handler, validation, services) and `@tibcosoftware/flogo-core-sdk` (`I*Contribution` model types) |
| `constructor(injector, http)` + `super(injector, http)` | `constructor(context: ServiceContributionContext)` + `super()` |
| `WiContributionUtils.getConnections(http, cat)` | `context.connectionService.getConnections(cat)` |
| `WiContributionUtils.getUniqueId(conn)` | `getUniqueId(conn)` from `@tibcosoftware/flogo-contrib-sdk` |
| `WiProxyCORSUtils` / Angular `Http` | `context.proxyCorsFactory` |
| `import "rxjs/add/operator/map"`, `obs.map(...)` | `import { map } from "rxjs/operators"`, `obs.pipe(map(...))` |
| `Observable.create(o => ...)`, `Observable.of(v)` | `new Observable<any>(o => ...)`, `of(v)` |
| Gulp, Babel, Karma, `package-lock.json` | `package.json`, `tsconfig.json`, `vite.config.mjs`, `.npmrc` from [§7](#7-build-and-package); pnpm |
| Go: `flogo-lib` `NewActivity(md)` | `activity.Register(&Activity{})` in `init()` and `metadata.go` ([§5](#5-runtime-code-go)) |
| Go: `context.GetInput("x").(string)` | `coerce.ToString(ctx.GetInput("x"))` |
| Go: `context.SetOutput(n, v)` | `err = ctx.SetOutput(n, v)`, and return the error |

Keep every descriptor `name`, field `name`, `ref` and connection category exactly as in 2.x, because existing apps store them. If you must move a contribution to a new Go path, add a `compatibility.refs` entry ([§4.1](#41-category-contributionjson)).

## 10. Troubleshooting

| Symptom | Cause / fix |
|---|---|
| `pnpm install` fails with 401/403 for `@tibcosoftware/...` | `NPM_AUTH_TOKEN` isn't set, lacks `read:packages`, or (TIBCO-internal) isn't SSO-authorized for the TIBCOSoftware org (§2) |
| Contribution missing from the palette | The `flogo3.extensions.local` path is wrong or unreadable (the extension shows an error with an **Edit Flogo settings** button); the folder name starts with `.` or `_`; `display.category` doesn't match `contribution.json`; or the descriptor `type` isn't `flogo:activity`/`trigger`/`connector`/`function` |
| Trigger settings or flow inputs don't populate | `display.category` is missing from the descriptor |
| UI behaviour missing (no dynamic dropdown, no validation) | `*.module.js` isn't next to the descriptor (did you copy `dist/` after compiling?), or the module has no `export default` class |
| UI fails to load: cannot resolve module `xyz` | Only the SDKs, `rxjs` and `lodash` are supplied at runtime. Bundle other libraries: don't add them to `externalLibs`, and ship any emitted chunk |
| App build fails with `Error parsing build output`; the log says `contribution metadata missing version or tag` | Add both `version` and `tag` to `contribution.json` (§4.1) |
| App build fails: package not found | The descriptor `ref` doesn't equal the Go module path + folder, or `go.mod` / `go.sum` are missing from the packaged folder |
| Activity panics on `interface conversion` | An input type assertion on a mapped value. Use `coerce.To*` (§5.3) |
| Trigger logs `unsupported trigger data` | Pass `Handle` a `map[string]interface{}` (§5.4) |
| Contribution still uses `flogo-lib` | 3.x can't run it. Port it ([§9](#9-migrating-from-2x)) |
