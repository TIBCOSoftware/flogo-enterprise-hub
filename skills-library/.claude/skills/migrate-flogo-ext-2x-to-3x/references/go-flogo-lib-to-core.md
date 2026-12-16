# Legacy Go: `flogo-lib` → `project-flogo/core`

Used only by SKILL.md **Step 7a** (optional, user-approved). Flogo 3.x runs only `github.com/project-flogo/core` contributions; code that imports `github.com/TIBCOSoftware/flogo-lib` or `github.com/TIBCOSoftware/flogo-contrib` must be ported.

If `go doc` fails in the user's module, read the core sources in the module cache (`$(go env GOMODCACHE)/github.com/project-flogo/core@<version>/`).

Checked against `flogo-lib` v0.5.9, `project-flogo/core` v1.6.25, `project-flogo/flow` v1.6.29, and `project-flogo/legacybridge` v0.9.4 (the official adapter that runs flogo-lib activities on core; its `activity.go` and `types.go` define the semantics this mapping preserves).

## 1. What must not change

- **The descriptor.** `activity.json` / `trigger.json` keep their `inputs` / `outputs` / `settings` names, types and order. Don't move `inputs` to `settings`, rename fields, or switch to the OSS `input` / `output` key names. The design-time UI and existing apps depend on them.
  > Some open-source ports of flogo-contrib activities moved inputs into settings or replaced fields with new ones. That breaks every existing app that uses the activity; the skill never does this.
- **The descriptor `ref`** and the Go package path. If they don't match, that's the existing STOP item (module relocation).
- **Behaviour on valid input.** Same outputs, same logged messages, same error texts, same shared-state semantics (§3).
- **Literals.** Run `check-literals.mjs` on each `.go` file too; it handles Go strings, raw strings and comments.

## 2. Imports

| flogo-lib / flogo-contrib | core |
|---|---|
| `github.com/TIBCOSoftware/flogo-lib/core/activity` | `github.com/project-flogo/core/activity` |
| `github.com/TIBCOSoftware/flogo-lib/core/trigger` | `github.com/project-flogo/core/trigger` |
| `github.com/TIBCOSoftware/flogo-lib/core/data` | `github.com/project-flogo/core/data` (types), `.../core/data/coerce` (conversions), `.../core/data/metadata` (struct mapping) |
| `github.com/TIBCOSoftware/flogo-lib/logger` | `github.com/project-flogo/core/support/log` |
| `github.com/TIBCOSoftware/flogo-lib/core/action` | `github.com/project-flogo/core/action` |
| `github.com/TIBCOSoftware/flogo-contrib/action/flow/test` (tests) | `github.com/project-flogo/core/support/test` |

## 3. Activity

| flogo-lib | core | Notes |
|---|---|---|
| `func NewActivity(metadata *activity.Metadata) activity.Activity { return &X{metadata: metadata, ...} }` | `func init() { _ = activity.Register(&X{ ...same field init... }) }` | **No factory.** flogo-lib created one shared instance per activity type; core treats an activity registered without a factory as a singleton shared by all flows (`activity.IsSingleton`). Keeps instance state (maps, mutexes, clients) shared exactly as before. Use a factory (`activity.Register(&X{}, New)` with `func New(ctx activity.InitContext) (activity.Activity, error)`) only if the V2 code read activity **settings** at creation |
| `metadata *activity.Metadata` field + `Metadata()` returning it | package var `var activityMd = activity.ToMetadata(&Input{}, &Output{})` in `activity.go`; `Metadata()` returns `activityMd`; delete the field. `metadata.go` holds only the structs | Go metadata replaces the JSON-parsed one (§5) |
| `context.GetInput(name).(T)` | `v, err := coerce.ToT(context.GetInput(name)); if err != nil { return false, err }`. Use `=` when `v` already exists, and inside nested blocks when `err` is the named result (`:=` there would shadow it) |
| `v, _ := context.GetInput(name).(T)` (comma-ok, error ignored) | `v, _ := coerce.ToT(context.GetInput(name))`, still ignoring the error |
| `v := context.GetInput(name)` then `if v != nil { ... v.(T) ... }` | add `v, err = coerce.ToT(v)` + error return right inside the `if`, before the assertion; keep the rest unchanged |
| `data.CoerceToString/Int/Boolean/Object/Array(...)` | `coerce.ToString/ToInt/ToBool/ToObject/ToArray(...)` |
| `data.CoerceToComplexObject(v)` then `.Value` | `v` itself (flogo-lib gave `{}` for nil; keep a nil check if V2 relied on it) | flogo-lib coerced every input to its declared type before `Eval`. core coerces only constant mappings; expression results arrive as-is (e.g. `float64` for numbers), so a bare type assertion can panic. Use the coerce function for the descriptor type (§5). Keep `!= nil` checks as they were |
| `context.SetOutput(name, v)` (no return) | `err = context.SetOutput(name, v); if err != nil { return false, err }` | core returns an error |
| `context.GetSetting(name)` | settings come through `activity.InitContext.Settings()` in a factory | Needs the factory form above |
| `context.TaskName()` | `context.Name()` | |
| `context.FlowDetails().Name()` / `.ID()` | `context.ActivityHost().Name()` / `.ID()` | |
| `context.ActivityHost().Reply(map[string]*data.Attribute, err)` / `Return(...)` | `context.ActivityHost().Reply(map[string]interface{}, err)` / `Return(...)` | Pass `attr.Value()` instead of the attribute |
| `context.ActivityHost().WorkingData()` | `context.ActivityHost().Scope()` | `GetAttr(n)` → `GetValue(n)`; `SetAttrValue` → `SetValue` |
| `context.GetInitValue(...)` | none; legacybridge returns `nil, false` | Replace with `nil, false` semantics and report |
| `&data.ComplexObject{Metadata: "...", Value: v}` passed as input (often in tests) | `v`; the dropped `Metadata` string (often `""`) shows as removed in check-literals, which is expected |
| `*data.ComplexObject` input: `.(*data.ComplexObject).Value` | the value itself (`map[string]interface{}` or `[]interface{}`) | An empty/missing complex_object was `{}` in flogo-lib; keep a `nil`/`""` → empty-object fallback if V2 relied on it |
| `*data.ComplexObject` output: `SetOutput(n, &data.ComplexObject{Value: v})` | `SetOutput(n, v)` | |

## 4. Logging

| flogo-lib | core |
|---|---|
| (package already has a core logger, e.g. `var pkgLog = log.ChildLogger(...)`, or a file imports core `log` as `log`) | reuse that logger; don't add a second `log` variable, which would clash with the `log` import. Point the old `log.X(...)` calls at it |
| `var log = logger.GetLogger("name")` | import the package under an alias, `flogolog "github.com/project-flogo/core/support/log"`, and write `var log = flogolog.ChildLogger(flogolog.RootLogger(), "name")`. The variable keeps its name, so no call site changes. (`var log = log.ChildLogger(...)` doesn't compile.) Keep the `"name"` string. Core prints child loggers as `flogo.<name>`; that prefix change is expected (mention it in the report) |
| `log.Debug/Info/Warn/Error[f](...)` | same method names |
| `log.SetLogLevel(level)` | `flogolog.SetLogLevel(log, level)` with the matching `flogolog` level constant. Report it in production code, since the engine normally sets levels; in tests it's fine |
| `logger.SetDefaultLogger(...)` | delete and report |

Inside `Eval`, `context.Logger()` is also available; don't switch to it unless needed, so messages stay identical.

## 5. Metadata structs (from the descriptor)

Create `metadata.go` next to the activity with one struct per descriptor section. The struct **type names** must be `Settings`, `Input`, `Output` (and for triggers `HandlerSettings`, `Reply`); core derives the section from the type name. Each field's `md` tag is the **exact** descriptor name, spaces and case included:

```go
type Input struct {
	KeyName string `md:"keyName,required"`
	Step    int    `md:"step"`
	Reset   bool   `md:"reset"`
}

type Output struct {
	Value int `md:"value"`
}
```

Add `,required` only where the descriptor says `"required": true`. Type mapping (legacybridge `ToNewTypeFromLegacy`):

| descriptor `type` | Go field type | coerce function |
|---|---|---|
| `string` | `string` | `coerce.ToString` |
| `integer` / `int` | `int` | `coerce.ToInt` |
| `long` | `int64` | `coerce.ToInt64` |
| `double` / `number` / `float64` | `float64` | `coerce.ToFloat64` |
| `boolean` / `bool` | `bool` | `coerce.ToBool` |
| `object` | `map[string]interface{}` | `coerce.ToObject` |
| `complex_object` | `interface{}` (it can hold an object **or an array**; flogo-lib passed the value through unchanged) | none |
| `array` | `[]interface{}` | `coerce.ToArray` |
| `params` | `map[string]string` | `coerce.ToParams` |
| `any` | `interface{}` | none |

The structs exist for metadata; reading inputs with `GetInput` + coerce (§3) keeps the diff small. Switching to `GetInputObject(&Input{})` is optional and needs `ToMap`/`FromMap` methods.

## 5a. Connections passed as `object` inputs

V2 activities often declare the connection as an input with `"type": "object"` and `"display": {"type": "connection"}`, then read `connectionInfo["settings"]` in Go. Flogo 3.x normally uses a connection manager (`"type": "connection"` plus a Go `connection.go`). Keep the V2 input and code unchanged; don't invent a connection manager. Report that runtime delivery of this object in 3.x is unverified and must be checked in a real app.

## 6. Trigger

| flogo-lib | core |
|---|---|
| `trigger.RegisterFactory(ref, f)`, generated registration, or an exported `NewFactory(md *trigger.Metadata) trigger.Factory` | `func init() { _ = trigger.Register(&MyTrigger{}, &MyFactory{}) }`; delete `NewFactory` and the factory's `metadata` field (the factory may become an empty struct). Put `triggerMd` next to `init()` |
| `md := trigger.NewMetadata(jsonMetadata)` | `var triggerMd = trigger.NewMetadata(&Settings{}, &HandlerSettings{}, &Output{}, &Reply{})` (omit a section if the descriptor doesn't have it or it's an empty list) |
| `Factory.New(config *trigger.Config) trigger.Trigger` | `New(config *trigger.Config) (trigger.Trigger, error)`; the factory also implements `Metadata() *trigger.Metadata` |
| `Trigger.Metadata()` | removed from the trigger (the factory has it) |
| `Init(runner action.Runner)` (old style) | `Initialize(ctx trigger.InitContext) error` |
| `ctx.GetHandlers() []*trigger.Handler` | `ctx.GetHandlers() []trigger.Handler` (interface) |
| `handler.GetSetting(n)` / `GetStringSetting(n)` | `v, _ := coerce.ToString(handler.Settings()[n])`. flogo-lib returned `""` on a conversion error, and so does this. In a condition use the if-init form (`if v, _ := coerce.ToString(...); v == "x"`); as a call argument, assign a local first. `$env`/`$property` values are resolved by core when the config loads (`Config.FixUp`) instead of at read time |
| `*trigger.Handler` as a field, parameter or slice type | `trigger.Handler` (an interface) |
| Layout of the new pieces | put `triggerMd` and `init()` where `NewFactory` was; an emptied factory struct keeps its braces as they were. `Metadata()` moves to the factory; reword its comment to `// Metadata implements trigger.Factory.Metadata`. Name a local for a setting `<name>Setting` if `<name>` is taken |
| `config.Settings[n]`, `config.GetSetting(n)` | `config.Settings[n]` |
| `handler.Handle(ctx, map[string]interface{}) (map[string]*data.Attribute, error)` | `handler.Handle(ctx, triggerData interface{}) (map[string]interface{}, error)` — results are plain values; replace `attr.Value()` reads with direct map reads |
| `Start() error`, `Stop() error` | same |
| `flogo-lib/engine/channels`: `channels.Get(name)` | `github.com/project-flogo/core/engine/channels`: `channels.Get(name)` returns a `Channel` interface. flogo-lib v0.5.9 returned a typed nil for an unknown name, so `if ch == nil` never fired and the next call panicked; core returns a real nil, so that check now returns its error. Keep the check and report the change |
| `ch.RegisterCallback(cb)` | same, but returns an `error`; return it from `Initialize` |
| `ch <- msg` (sending on the channel) | `ch.Publish(msg)` (or `PublishNoWait(msg)` if V2 used a non-blocking `select`) |
| `channels.Add("name:size")` / `channels.Close()` (usually in tests or app code) | `channels.New(channels.Decode("name:size"))` (keeps the descriptor literal; `Decode` splits it) before the engine starts / `channels.Stop()`. These are pre-0.5.9 APIs, so the V2 baseline won't compile such tests; that's expected |
| (none: flogo-lib channels dispatched as soon as they were added) | core channels deliver nothing until `channels.Start()`, and a started channel rejects `RegisterCallback`. In tests, add `err = channels.Start(); assert.Nil(t, err)` after the trigger is initialised and started and before the first `Publish`, and report the added line |
| Message type switch or assertion on `map[string]*data.Attribute`, then a loop copying `attr.Value()` | assert `map[string]interface{}`; keep the loop and replace `attr.Value()` with `attr`. Report that a plain-map message is now copied instead of passed by reference |

Tested on the legacy `timer` and `channel` triggers. Descriptor default `value`s aren't carried by `md` tags; if code relied on a default for a missing setting, keep that fallback in code and report it.

## 7. Tests

| flogo-lib | core |
|---|---|
| `activity.NewMetadata(string(jsonBytes))` read from `activity.json` | `act.Metadata()` (or `activityMd`); drop the JSON reading helper |
| `trigger.NewMetadata(string(jsonBytes))` read from `trigger.json` (often a cached `getTestMetadata` helper) | drop the helper and the `md :=` lines; the factory carries `triggerMd`. This is the one helper that is deleted rather than ported. The `- "trigger.json"` literal is expected |
| `f := &MyFactory{metadata: md}` / `NewFactory(md)` | `f := &MyFactory{}` |
| `trg := f.New(config)` | `trg, err := f.New(config)` followed by `assert.Nil(t, err)` (same as the activity factory row) |
| A legacy `ref` inside test config JSON | keep it; `InitTrigger` ignores it |
| `act := NewActivity(md); if act == nil {...}` (a "create" test) | `act := activity.Get(activity.GetRef(&X{})); if act == nil {...}`, which checks the `init()` registration the same way |
| `act := NewActivity(md)` | `act := &X{ ...same init... }` for singletons, or for factories `act, err := New(test.NewActivityInitContext(settings, mapper.NewFactory(resolve.GetBasicResolver())))` followed by `assert.Nil(t, err)` (pass `nil` when there are no settings; imports `github.com/project-flogo/core/data/mapper` and `.../core/data/resolve`) |
| `test.NewTestActivityContext(md)` | `test.NewActivityContext(act.Metadata())` |
| `tc.SetInput`, `tc.GetOutput` | same |
| `flogo-lib/util/test`: `InitTrigger(...)`, `NewDummyAction(f)` | `github.com/project-flogo/core/support/test`: `InitTrigger(factory, config, actions)`, `NewDummyAction(f)` |
| A test runner implementing the old `action.Runner` (`Run(ctx, act, uri, options)`) | leave it if it still compiles and is unused; report it |

Delete commented-out legacy imports (`//"github.com/TIBCOSoftware/..."`) like the TypeScript step does. Keep the test names, inputs and assertions, and port unused test helpers rather than deleting them (their literals stay checkable). Tests that need a live service or a fixture file the repo doesn't have may still fail after the port; report them, as Step 0 does.

**Half-ported packages.** Often the production code is already on core and only an old test still imports flogo-lib and uses package symbols that were removed since (`NewActivity`, an old `Connection` type, constants). Port the flogo-lib calls by this table; map removed symbols to the package's current equivalents, or re-add constants whose values match the descriptor; list each in the report. If a symbol has no clear equivalent, leave the test file unported and report it. Don't touch the already-core files, even if they differ from this reference (e.g. a factory that reads no settings, or `md` tags missing `,required`); report the difference instead. A test that relied on a fresh instance per `NewActivity` call must now construct a fresh struct, as in the row above.

## 8. `go.mod`

1. Remove `github.com/TIBCOSoftware/flogo-lib` and `github.com/TIBCOSoftware/flogo-contrib` from `require` once no file imports them.
2. `go get github.com/project-flogo/core@latest` (and `github.com/project-flogo/flow@latest` only if something imports it), then `go mod tidy`. If `vendor/` exists, `go mod vendor`.
3. Report every `go.mod` line that changed outside project-flogo and flogo-lib (tidy often drops or adds indirect modules).
4. If there's no `go.mod` (GOPATH-era code), don't create one in the user's tree without asking (SKILL.md F6). Verify in the throwaway module instead (SKILL.md Step 7a).
