# V2 → V3 API Mapping Reference

Lookup tables for rewriting V2 (Angular 2 + `wi-studio`) contribution UI code into V3 (`@tibcosoftware/flogo-contrib-sdk` + `@tibcosoftware/flogo-core-sdk` `^3.0.0`).
Signatures were checked against the 3.0.44 typings (re-verified with 3.0.60) and against 15 hand-migrated V3 connectors.
Rows marked **(unverified)** are inferred and should be checked during the build step.

Abbreviations: **contrib** = `@tibcosoftware/flogo-contrib-sdk`, **core** = `@tibcosoftware/flogo-core-sdk`.

> The SDK packages are published as `@tibcosoftware/*` on GitHub Packages. The older `@tibco/*` scope is not used by 3.x contributions.

---

## 1. Imports

### 1.1 Remove completely

| V2 import | V3 |
|---|---|
| `@angular/core`: `Injectable`, `Inject`, `Injector`, `NgModule` | delete |
| `@angular/common`: `CommonModule` | delete |
| `@angular/http`: `Http`, `HttpModule`, `Response`, `Headers`, `RequestOptions` | delete. Type responses as `any` or `HttpResponse<any>` (contrib) |
| `@angular/http`: `URLSearchParams` | delete the import. The browser global `URLSearchParams` has the same `set()`/`toString()` |
| `wi-studio/app/contrib/wi-contrib`: `WiContrib`, `WiServiceContribution` | delete (decorator and NgModule token) |
| `wi-studio/app/contrib/wi-contrib`: `WiContributionUtils`, `WiProxyCORSUtils`, `WiContribModelService` | delete. Use context services (§3) |
| `wi-studio/app/contrib/wi-contrib`: `WiServiceProviderContribution`, `AbstractContribFieldProvider`, `AbstractContribValidationProvider` | delete. Move their logic into `value()` / `validate()` of the handler |
| `rxjs/Rx`, `rxjs/add/operator/*`, `rxjs/add/observable/*` (side-effect imports) | delete. Use pipeable operators (§6) |
| `wi-studio/common/rxjs-extensions` (named or side-effect import) | named symbols (`Observable`, `ObservableInput`, ...) from `rxjs`; delete the side-effect import |
| anything from `wi-studio/app/contrib/wi-contrib-internal` | **STOP and flag** (§10) |

### 1.2 Symbol → V3 package

V2 code imported these from `wi-studio/app/contrib/wi-contrib`, `wi-studio/common/models/contrib`, `wi-studio/common/models/validation` or `wi-studio/common/models/messaging`. In V3, import by symbol:

| Symbol | V3 package | Notes |
|---|---|---|
| `WiServiceHandlerContribution` | contrib | now generic: `WiServiceHandlerContribution<T>` |
| `ServiceContributionContext` | contrib | constructor argument |
| `ConnectionService`, `ConfigurationService`, `AppModelService`, `ProxyCorsFactory`, `IProxyCORSUtils` | contrib | field types for stored services |
| `HttpResponse`, `HttpErrorResponse` | contrib | optional typing for `send()` results |
| `IValidationResult`, `ValidationResult`, `ValidationError`, `IValidationError`, `ValidationWarning` | contrib | |
| `IActionResult`, `ActionResult` | contrib | |
| `AUTHENTICATION_TYPE`, `AuthenticationResult`, `IAuthenticationResult`, `OAuthData` | contrib | `BASIC`, `OAUTH1`, `OAUTH2`, `OAUTH2_TWOLEG` |
| `getUniqueId` | contrib | standalone function: `getUniqueId(ctx)` |
| `jsonToSchema`, `extractJsonFromPath`, `validateSchema` | contrib | were `ContributionHelper.*` static methods |
| `WiContribMessaging`, `IMessaging` | contrib | still available |
| `IActivityContribution`, `ITriggerContribution`, `IConnectorContribution`, `IContributionTypes` | core | |
| `IFieldDefinition`, `IConnectionAllowedValue` | core | |
| `ICreateFlowActionContext`, `CreateFlowActionResult`, `ICreateFlowActionResult` | core | trigger "create flow" action |
| `IModelService`, `ITriggerElement`, `IFlow`, `ITriggerFlowModelMapping`, `IApplication`, `MODE`, `METADATA` | core | |
| `APP_DEPLOYMENT` | core | `{ CLOUD: "CLOUD", ON_PREMISE: "ON_PREMISE" }`. The string literal `"CLOUD"` also works |
| `HTTP_METHOD`, `ISSLOptions` | core | `ISSLOptions` = `{ key?, cert?, ca?, ciphers? }` |
| `IApplicationConfiguration` | core | type of `getAppConfig()` result (`.deployment`) |

### 1.3 Third-party imports

| V2 | V3 |
|---|---|
| `import { Observable } from "rxjs/Observable"` | `import { Observable, of, from, zip, forkJoin, throwError, EMPTY } from "rxjs"` |
| `import "rxjs/add/operator/map"` etc. | `import { map, switchMap, mergeMap, catchError, filter, reduce, tap, take, toArray } from "rxjs/operators"` |
| `import { of } from "rxjs/observable/of"` | `import { of } from "rxjs"` |
| `import * as lodash from "lodash"` / `import * as _ from "lodash"` | `import { cloneDeep, assign, isEmpty } from "lodash-es"`, named imports only |

The `vite.config.mjs` build **fails** on any `lodash` import, on `import * as X from "lodash-es"`, and on any `rxjs/<x>` path other than `rxjs/operators`.

---

## 2. Class shape

| Aspect | V2 | V3 |
|---|---|---|
| Files | `activity.ts` + `activity.module.ts` (NgModule) + optional `index.ts` | **one** `activity.module.ts` / `trigger.module.ts` / `connector.module.ts` containing the class |
| Decorators | `@Injectable()`, `@WiContrib({})` | none |
| Export | `export class X` registered by `NgModule({ providers: [{ provide: WiServiceContribution, useClass: X }] })` | `export default class X` |
| Base class | `extends WiServiceHandlerContribution` | `extends WiServiceHandlerContribution<IActivityContribution>` (or `<ITriggerContribution>` / `<IConnectorContribution>`) |
| Constructor (uses services) | `constructor(@Inject(Injector) injector, private http: Http) { super(injector, http); }` | `constructor(context: ServiceContributionContext) { super(); this.connectionService = context.connectionService; }` |
| Constructor (no services) | same as above | `constructor() { super(); }` |
| `this.http` | Angular `Http` | gone. Every call that took `this.http` maps to a context service (§3) |
| Helper classes | took `http: Http` as a parameter | take `ProxyCorsFactory` (pass `this.proxyCorsFactory`) and get the same rewrites |

Locate the V2 handler class from the NgModule's `useClass:`, not from the file name. Names vary (`activity.ts`, `fooHandler.ts`, `connection.ts`, `client.ts`).

```ts
// V3 skeleton (merged layout)
import { Observable, of } from "rxjs";
import { map } from "rxjs/operators";
import { IActivityContribution, IConnectorContribution } from "@tibcosoftware/flogo-core-sdk";
import { WiServiceHandlerContribution, ServiceContributionContext, ConnectionService,
         IValidationResult, ValidationResult, IActionResult } from "@tibcosoftware/flogo-contrib-sdk";

export default class FooActivityContribution extends WiServiceHandlerContribution<IActivityContribution> {
    private connectionService: ConnectionService;

    constructor(context: ServiceContributionContext) {
        super();
        this.connectionService = context.connectionService;
    }

    value = (fieldName: string, context: IActivityContribution): Observable<any> | any => { return null; }
    validate = (fieldName: string, context: IActivityContribution): Observable<IValidationResult> | IValidationResult => { return null; }
}
```

---

## 3. Context services

`ServiceContributionContext` provides: `connectionService`, `configurationService`, `proxyCorsFactory`, `modelService`, `appModelService`.

### 3.1 Connections: `ConnectionService`

| V2 | V3 |
|---|---|
| `WiContributionUtils.getConnections(this.http, "Cat")` | `this.connectionService.getConnections("Cat")` |
| `WiContributionUtils.getConnections(this.http, "Cat", "connectorName")` | `this.connectionService.getConnections("Cat", "connectorName")`. **Keep the 2nd argument** when several connectors share a category |
| `WiContributionUtils.getConnection(this.http, id)` | `(this.connectionService.getConnection(id) as any).pipe(...)`. The return type is a union, so cast before `.pipe` |
| `WiContributionUtils.getUniqueId(conn)` | `getUniqueId(conn)` (contrib) |
| `WiContributionUtils.getUniqueId(context)` (connector's own id) | `getUniqueId(context)` |

The category string (`"Cat"`) must stay exactly as it was. Other repos may look connections up by it.

### 3.2 Environment and app config: `ConfigurationService`

| V2 | V3 |
|---|---|
| `WiContributionUtils.getEnvironment(this.http, "KEY")` | `this.configService.getEnvironment("KEY")`, which emits `{ value }` |
| `WiContributionUtils.getAppConfig(this.http)` | `this.configService.getAppConfig()`, which emits `IApplicationConfiguration` (`.deployment`) |

```ts
// V2
return Observable.create(o => WiContributionUtils.getEnvironment(this.http, "OAUTH_REDIRECT_URL")
    .subscribe(d => { o.next(d.value); o.complete(); }));
// V3
return this.configService.getEnvironment("OAUTH_REDIRECT_URL").pipe(map(d => d.value));
```

### 3.3 HTTP: `ProxyCorsFactory` / `IProxyCORSUtils`

| V2 | V3 |
|---|---|
| `WiProxyCORSUtils.createRequest(this.http, url)` | `this.proxyCorsFactory.createRequest(url)` |
| HTTPS with client certs (manual `https` options) | `this.proxyCorsFactory.createSSLRequest(url).addSSLKeyCert({ ca, cert, key })` |
| Return type `: WiProxyCORSUtils` | `: IProxyCORSUtils` |
| Builder: `.addMethod("POST").addHeader(k, v).addQueryParams(k, v).addBody(b).addAuthorization(v).excludeHeaders(["origin"])` | **unchanged**, same chain |
| `.send().subscribe((res: Response) => res.json())` | `.send().pipe(map(res => res.body))`. The body is already parsed |
| `res.status`, `res.headers` | unchanged |
| Error: `err._body`, `err.json()` | `err.error` (`HttpErrorResponse.error`) or `err.message`. Some V3 code reads `err.body`; prefer `err.error ?? err.body` |

Keep `.excludeHeaders(["origin"])` on OAuth token requests. Token endpoints often reject the browser `Origin` header.

### 3.4 Model services (triggers)

| V2 | V3 |
|---|---|
| `this.getModelService()`, injected `WiContribModelService` | `context.modelService` (`IModelService`, core). Store it in the constructor |
| `modelService.createTriggerElement(...)`, `createFlow(...)`, `createMapping()`, `createMapExpression().setExpression(...)`, `CreateFlowActionResult.newActionResult()` | unchanged API. Only the import moves to core |
| *(no V2 equivalent)* | `context.appModelService.getLinkedTriggers(flowId)`, `getAppFlows(excludeCurrent)`, `getAppFlowByResourceId(id)` |

---

## 4. Connection dropdown (canonical)

```ts
// V2
return Observable.create(observer => {
    let refs = [];
    WiContributionUtils.getConnections(this.http, "Acme").subscribe((data: IConnectorContribution[]) => {
        data.forEach(c => {
            for (let s of c.settings) {
                if (s.name === "name") { refs.push({ unique_id: WiContributionUtils.getUniqueId(c), name: s.value }); break; }
            }
        });
        observer.next(refs);
    });
});

// V3: the V2 loop body moves into map() unchanged; only the API calls change
return this.connectionService.getConnections("Acme").pipe(
    map((data: IConnectorContribution[]) => {
        let refs = [];
        data.forEach(c => {
            for (let s of c.settings) {
                if (s.name === "name") { refs.push({ unique_id: getUniqueId(c), name: s.value }); break; }
            }
        });
        return refs;
    })
);
```

- Keep the V2 loop logic: which connections are listed, and the item shape, must not change. Some hand-migrated repos rewrote it as `data.map(...)`, which also lists connections without a `name`. The skill doesn't do that.
- Prefer `getUniqueId(c)`. Some migrated repos use `(c as any).id`; both return the same id.
- **Preserve stored values verbatim.** If V2 stored `"conn://" + getUniqueId(conn)`, V3 must store exactly that. Never switch to the connection name; that breaks existing apps. Saved apps hold these strings, and the Go side resolves them.

---

## 5. `value` / `validate` / `action` conventions

| Topic | Rule |
|---|---|
| `value()` default | `return null` |
| `validate()` default | `return null` or `ValidationResult.newValidationResult()`; both are accepted |
| Visibility | `ValidationResult.newValidationResult().setVisible(bool)` |
| Read-only | `.setReadOnly(bool)` |
| Field error | `.setValid(false).setError("<PREFIX>-NNNN", "message")`. Keep the existing error codes |
| Warning | `.setWarning(code, msg)` |
| Sync results | return the value or `IValidationResult` directly. No observable is needed |
| Connector Save | keep `{"name": "Save"}` in `connector.json` `actions` (that entry renders the button). In TS, remove **only** the duplicate-connection-name check. Keep all other Save logic in `action()` / `validate("Save")`: connectivity tests, token fetches, readonly toggles, result building. If Save did nothing else, `action()` returns `null` for it. See SKILL.md Step 6 |
| Connection `name` field | in `connector.json`: `"display": { "visible": false }`. V3 hides it; the duplicate-name check is gone. Leave `required` unchanged. |
| `action()` for unhandled names | `return null` |
| OAuth popup result | `ActionResult.newActionResult().setResult({ context, authType: AUTHENTICATION_TYPE.OAUTH2, authData: { authLoginUrl, authStateQueryParam: "state" } })`. Unchanged from V2 |
| Non-popup auth (Basic, Client Credentials, JWT) | `setResult({ context, authType: AUTHENTICATION_TYPE.BASIC, authData: {} })` |
| Action failure | `ActionResult.newActionResult().setSuccess(false).setResult(new ValidationError("CODE", msg))` |
| Dynamic icon | the field `"METADATA:ICON"` in `value()` |
| Field names | **never rename**, including misspellings (`seviceaccountkey`); saved apps reference them |

---

## 6. RxJS 5 → 6 rewrites

Operators come from `rxjs/operators` only; creation functions come from `rxjs`.

| V2 (rxjs 5) | V3 |
|---|---|
| `Observable.create(o => { ... })` that wraps **no** V2 API and has **no** `.subscribe` inside (single value, event listeners, messaging) | `new Observable<any>(o => { ... })`. Change only the token and keep the body byte-for-byte. `Observable.create` is deprecated and must not remain. If the body contains `.subscribe`, use §6a instead |
| `Observable.create(o => src.subscribe(d => o.next(f(d)), e => o.next(g)))` | `src.pipe(map(f), catchError(() => of(g)))` |
| `Observable.create(o => a.subscribe(x => b(x).subscribe(y => o.next(y))))` (nested subscribe) | `a.pipe(switchMap(x => b(x)))` |
| `x.map(f)` / `x.filter(f)` / `x.do(f)` | `x.pipe(map(f))` / `pipe(filter(f))` / `pipe(tap(f))` |
| Chain `Observable.of(v).map(a).map(b)` | one pipe, same order: `of(v).pipe(map(a), map(b))` |
| `x.flatMap(f)` / `x.mergeMap(f)` | `x.pipe(mergeMap(f))` |
| `x.switchMap(f)` | `x.pipe(switchMap(f))` |
| `x.catch(f)` | `x.pipe(catchError(f))` |
| `Observable.throw(e)` | `throwError(() => e)` (the host runtime uses rxjs 7). `throwError(e)` also compiles |
| `Observable.of(x)` / `Observable.from(x)` | `of(x)` / `from(x)` |
| `Observable.zip(a, b, (x, y) => r)` | `zip(a, b).pipe(map(([x, y]) => r))` |
| `Observable.forkJoin(a, b)` | `forkJoin([a, b])` |
| `Observable.from(arr).filter(f).reduce(r, s)` | `from(arr).pipe(filter(f), reduce(r, s))` |
| Swallowing HTTP errors in a dropdown (`o.next([])`) | `catchError(err => throwError(() => ({ message: "..." })))` so the user sees the error. Optional |

### 6a. Avoid `.subscribe`

Handlers and helpers should **return Observable chains** and let the platform subscribe. Manual `.subscribe` inside handler code leaks subscriptions, loses errors and hides ordering bugs. Rewrite every `.subscribe` you can. Keep the logic inside the callbacks byte-for-byte and move it into the matching operator.

| V2 shape | V3 |
|---|---|
| `new/create Observable(o => src.subscribe(d => { ...; o.next(r); }))` | `src.pipe(map(d => { ...; return r; }))` |
| …with an error callback `e => o.next(fallback)` / `o.error(x)` | `…pipe(map(...), catchError(e => of(fallback)))` / `catchError(e => throwError(() => x))` |
| Nested: `a.subscribe(x => b(x).subscribe(y => o.next(f(y))))` | `a.pipe(switchMap(x => b(x)), map(f))`. Use `mergeMap` if every inner result must be kept |
| Several independent sources joined with counters or flags, then `o.next` | `forkJoin([a, b, c]).pipe(map(([x, y, z]) => ...))`. Add `take(1)` to any input that may not complete (see "`forkJoin` and `toArray` wait for completion" below) |
| Side effect only (`src.subscribe(d => this.cache = d)`) inside a chain that is returned | `tap(d => { this.cache = d; })` in that chain |
| Callback that runs only after an async value is ready, and **its result is returned** | Put the call in the chain: `switchMap(v => ...)` or `map(v => ...)`, and return the chain |
| Loop that subscribes per item and pushes into an array | `forkJoin(items.map(i => f(i)))` or `from(items).pipe(mergeMap(f), toArray())`. Same completion rule: `take(1)` on `f(i)` if it may not complete |
| V2 API Observable feeding a **callback** library (e.g. `getConnection(...).subscribe(c => sdk.call(args, (err, res) => o.next(...)))`) | `getConnection(...).pipe(switchMap(c => new Observable<any>(o => { sdk.call(args, (err, res) => o.next(...)); })))`. Move the callback body and any accumulator variable (e.g. `let items = []`) inside unchanged, and keep pass-through operators such as `map(d => d)` as they were |

**Fire-and-forget subscribes** (`x.subscribe()` whose result is ignored, e.g. `getAppConfig().subscribe(...)` in V2) are the one case where removing `.subscribe` changes behaviour: without a subscriber, the call never runs. Chain it into the Observable the method already returns (`pipe(switchMap(() => ...))` / `tap`). If the method returns a plain value and can't return an Observable, **keep the `.subscribe`** and list it in the report. Chaining also turns a V2 race (the side effect may have landed after it was needed) into a guaranteed order. Report that as a behaviour change.

**`catchError` placement** depends on what the V2 `error` callback did:
- **Rethrows, errors, or never emits** (`o.error(x)` → `throwError(() => x)`; nothing → `NEVER`; completes → `EMPTY`): put `catchError` directly after the operator that replaced the V2 source, **before** any `switchMap`/`map` carrying the V2 success callback. Nothing it returns reaches the success operators, and it catches only what the V2 `error` callback caught.
- **Emits a fallback value** (`o.next(fallback)` → `of(fallback)`): put `catchError` **after** the success operators, as in the rows above. Placed before them, the fallback would run through the success `map`/`switchMap` and come out processed like a real response (`map(f)` turns `of(g)` into `f(g)`), which V2 never did. This position also catches errors thrown by the success logic itself. If that logic can throw (e.g. parsing a response body), mention in the report that such errors now yield the fallback.

**`forkJoin` and `toArray` wait for completion.** They emit only after every input **completes**. A V2 Observable body kept byte-for-byte (`new Observable<any>(o => { ...; o.next(r); })`) or a callback bridge often calls `next` but never `complete`, so a `forkJoin` over it never emits and the field or action hangs. V2 counter/flag code fired on the first value. For each input that isn't known to complete (preserved `new Observable` bodies, callback bridges, event sources), add `take(1)` to that input: `forkJoin([a.pipe(take(1)), b])`, `forkJoin(items.map(i => f(i).pipe(take(1))))`, `mergeMap(i => f(i).pipe(take(1))), toArray()`. SDK request Observables complete on their own and need no `take(1)`.

**`throwError(() => e)`:** use the factory form. `rxjs` is external in `vite.config.mjs`, so the host's rxjs 7 runs it; rxjs 6.5.3 in `package.json` is only for typechecking.

**Unavoidable:** bridging a non-Observable callback or event API is done with `new Observable<any>(o => { ... })`, with no `.subscribe` inside. Any `.subscribe` that remains must be listed in the Step 8 report with a one-line reason.

---

## 7. Angular leftovers

| V2 | V3 |
|---|---|
| `rsp.json()` | `rsp.body` |
| `err._body`, `err.json()` | `err.error` / `err.message` |
| `new URLSearchParams()` from `@angular/http` | browser `new URLSearchParams()` (drop the import) |
| `(res: Response) =>` | `(res: any) =>` or `HttpResponse<any>` |
| `super(injector, http)` | `super()` |
| Helper/service class taking `http: Http` | take `proxyCorsFactory: ProxyCorsFactory`; caller passes `this.proxyCorsFactory` |

---

## 8. Patterns that must be rewritten, not just ported

| Pattern | Why | Fix |
|---|---|---|
| **Module-level connection cache**, e.g. `let connectinMap = {}` filled in `value("connection")` and read in other fields | In V3 the module may be re-instantiated. The cache is empty when an activity is reopened and holds unresolved app properties | Fetch on demand: `(this.connectionService.getConnection(id) as any).pipe(map(conn => /* read conn.settings */))`, then `switchMap` into the dependent request. Put the lookup in one private helper (e.g. `getConnectionInfo(id)`) and reuse it. Keep each field's V2 return shape: fields that returned a plain value or `null` still do, and only fields that need the connection return the Observable chain. Delete the cache variable, the code that filled it, and any `console.log` that only printed it, and say so in the report. An extra `getConnection` per call is expected |
| Static maps keyed by `getUniqueId(context)` (e.g. an OAuth auth-code cache) | Keyed by a stable id, so they survive reopening | Fine to keep |
| Commented-out or deprecated handler leaving a `*.module.ts` with **no default export** | The V3 host expects a default export | Delete the UI file. The activity works without one |
| Handler where every method returns `null` | Dead code | Delete the UI file |
| `switch` fall-through without `break` | `noFallthroughCasesInSwitch` fails typecheck/build | **Don't just add `break`.** A `break` makes the function return `undefined` where V2 continued into the next case. Trace what V2 did for the falling-through path, and end the case with exactly that, e.g. `return null;` when the next case's condition is also false and execution reaches `default: return null`. If the next case could produce a different value on that path, duplicate that code into the case (literals unchanged) and note it in the report |
| `error` callback that neither emits nor errors (the V2 Observable just never completes) | Converting it naively changes behaviour | Use `catchError(() => NEVER)` to keep the V2 hang, and flag it in the report as a V2 bug |
| Unused imports (`@angular/http`, `WiContribModelService`, `lodash`) | Breaks the build or bloats the bundle | Remove |
| Copy-pasted request branches (http/https × auth × SSL) | Not required, but the V3 SSL API simplifies them | One builder: `isHttps ? createSSLRequest(u) : createRequest(u)`, then add the auth header and `addSSLKeyCert` conditionally |

---

## 9. File-selector values

In V3 a `fileselector` setting value can arrive in **three shapes**: a plain base64 string, a `{ filename, content }` object, or a JSON string of that object. Normalise it before use:

```ts
private parseCertField(fieldValue: any, defaultFilename: string): { filename: string; content: string } | null {
    if (!fieldValue) {
        return null;
    }
    if (typeof fieldValue === 'string') {
        const trimmed = fieldValue.trim();
        if (trimmed.startsWith('{')) {
            try {
                const parsed = JSON.parse(trimmed);
                if (parsed && typeof parsed === 'object' && parsed.content) {
                    return { filename: parsed.filename, content: parsed.content };
                }
            } catch (_e) {
                // not JSON: plain base64 string
            }
        }
        return { filename: defaultFilename, content: fieldValue };
    }
    if (typeof fieldValue === 'object' && fieldValue.content) {
        return { filename: fieldValue.filename, content: fieldValue.content };
    }
    return null;
}
```

On the Go side, an empty file field may arrive as `{"content":""}`. Report this; don't change Go.

---

## 10. STOP and flag (do not migrate automatically)

Report each of these to the user with file and line, and leave the code for a person to decide.

| Found | Why it's out of scope |
|---|---|
| Imports from `wi-studio/app/contrib/wi-contrib-internal`, `createInternal*(...)` request calls, or V2 services that aren't in the V3 SDK (not exported by `@tibcosoftware/flogo-contrib-sdk`) | Platform-internal services that external contributions can't use; there's no V3 replacement to map to |
| Swagger / OpenAPI spec parsing done through a platform service rather than a bundled library | Not available to external contributions |
| Native-library supplement (`supplement/` dir, `"supplement": true` in `contribution.json`, CGO flags, `.so`/`.dll`/large zips) | Needs build-pipeline changes (CGO, packaging) that the skill can't verify |
| Go module path relocation (changing the `go.mod` module path or descriptor `ref`s) and `compatibility.refs` | Changes runtime refs for existing apps; needs an owner decision |
| A connection used by **other repos** (shared provider: connection category, Go import path, `GetConnection()` return type) | Changing any of these breaks consumer repos at runtime. Leave Go untouched |
| `conn://` reference format | Must stay byte-identical (§4) |
| Hard-coded secrets or placeholder client secrets for a vendor-managed OAuth app | Never carry secrets into V3; the contributor must decide how users supply their own credentials |
