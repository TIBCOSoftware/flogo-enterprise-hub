# Worked Example: API key / OAuth2 connector (`Acme` `connector/acmeconn`)

An illustrative connector in a category `Acme`, written in the V2 style and migrated the way the skill does it. The V3 code typechecks against `@tibcosoftware/flogo-contrib-sdk` / `@tibcosoftware/flogo-core-sdk` 3.x. `// ...` marks omitted lines.

| Item | V2 | V3 |
|---|---|---|
| Files | `connector.ts` + `connector.module.ts` (NgModule) | `connector.module.ts`, with the class merged in |
| Class | `AcmeConnectorService` | `AcmeConnectorService` (the skill keeps the V2 name; only the default export matters to the host) |
| Behaviour | API key, OAuth2 (Authorization Code popup and Client Credentials) | same |

---

## 1. Module file: delete the NgModule

**V2 `connector.module.ts`**, deleted entirely:

```ts
import {HttpModule} from "@angular/http";
import {NgModule} from "@angular/core";
import {WiServiceContribution} from "wi-studio/app/contrib/wi-contrib";
import {AcmeConnectorService} from "./connector";

@NgModule({
    imports: [
        HttpModule
    ],
    providers: [
        {
            provide: WiServiceContribution,
            useClass: AcmeConnectorService
        }
    ]
})
export default class AcmeConnectorModule {

}
```

The `useClass:` entry identifies which class to migrate. `connector.ts` is then `git mv`'d onto `connector.module.ts`.

---

## 2. Imports

**V2 `connector.ts`**

```ts
import { Inject, Injectable, Injector } from "@angular/core";
import { Http, Response, URLSearchParams } from "@angular/http";
import { WiContrib, WiServiceHandlerContribution, WiContributionUtils, AUTHENTICATION_TYPE, WiProxyCORSUtils } from "wi-studio/app/contrib/wi-contrib";
import { IConnectorContribution, IFieldDefinition } from "wi-studio/common/models/contrib";
import { IValidationResult, ValidationResult, ValidationError } from "wi-studio/common/models/validation";
import { IActionResult, ActionResult } from "wi-studio/common/models/contrib";
import { Observable } from "rxjs/Observable";
import * as lodash from "lodash";
```

**V3 `connector.module.ts`**

```ts
import {
    WiServiceHandlerContribution, ConfigurationService, ConnectionService, IProxyCORSUtils, ProxyCorsFactory,
    ServiceContributionContext, IActionResult, ActionResult, getUniqueId, ValidationResult, ValidationError,
    IValidationResult, AUTHENTICATION_TYPE
} from "@tibcosoftware/flogo-contrib-sdk";
import { IConnectorContribution, IFieldDefinition } from "@tibcosoftware/flogo-core-sdk";
import { Observable, zip, of, throwError } from "rxjs";
import { map, switchMap, catchError } from "rxjs/operators";
import { assign } from "lodash-es";
```

What changed:
- **Angular imports dropped.** `URLSearchParams` is now the browser global, and `Response` is no longer needed.
- **wi-studio symbols re-homed by symbol, not by old path.** Handler, validation, action, auth and `getUniqueId` come from **contrib**; model interfaces come from **core**.
- **Utility classes replaced.** `WiContributionUtils` and `WiProxyCORSUtils` are gone, replaced by services from the context.
- **lodash.** `lodash.assign` becomes the named import `assign` from `lodash-es`.

---

## 3. Class declaration and constructor

**V2**

```ts
@Injectable()
@WiContrib({})
export class AcmeConnectorService extends WiServiceHandlerContribution {

    private static tokenCache = new Map();

    constructor(@Inject(Injector) injector, private http: Http) {
        super(injector, http);
    }
```

**V3**

```ts
export default class AcmeConnectorService extends WiServiceHandlerContribution<IConnectorContribution> {

    private static tokenCache = new Map();
    private configService: ConfigurationService;
    private connectionService: ConnectionService;
    private proxyCorsFactory: ProxyCorsFactory;

    constructor(context: ServiceContributionContext) {
        super();
        this.configService = context.configurationService;
        this.connectionService = context.connectionService;
        this.proxyCorsFactory = context.proxyCorsFactory;
    }
```

What changed:
- **Decorators and NgModule.** Both are removed, and the class becomes a `default` export.
- **Base class.** It now has a type parameter, `<IConnectorContribution>`.
- **Constructor.** Instead of `this.http`, it stores the three services the class uses.
- **Static `tokenCache`.** It's kept, because it's keyed by `getUniqueId(context)` and so survives a reopen (unlike a plain module-level cache of connections; see api-mapping §8).

---

## 4. `value()`: replacing `Observable.create`

**V2**

```ts
        if (fieldName === "tokenStyle") {
            let authType: IFieldDefinition = context.getField("authType");
            if (authType && authType.value === "OAuth2") {
                return Observable.create(observer => {
                    let grantType: IFieldDefinition = context.getField("grantType");
                    if (grantType.value === "Authorization Code") {
                        observer.next("Body");
                    } else {
                        observer.next(null);
                    }
                });
            }
            return null;
        } else if (fieldName === "callbackURL") {
            return Observable.create(observer => {
                let authType: IFieldDefinition = context.getField("authType");
                if (authType && authType.value === "OAuth2") {
                    WiContributionUtils.getEnvironment(this.http, "OAUTH_REDIRECT_URL").subscribe(data => {
                        observer.next(data.value);
                        observer.complete();
                    });
                } else {
                    observer.next(null);
                    observer.complete();
                }
            });
        }
```

**V3**

```ts
        if (fieldName === "tokenStyle") {
            let authType: IFieldDefinition = context.getField("authType");
            if (authType && authType.value === "OAuth2") {
                return new Observable<any>(observer => {
                    let grantType: IFieldDefinition = context.getField("grantType");
                    if (grantType.value === "Authorization Code") {
                        observer.next("Body");
                    } else {
                        observer.next(null);
                    }
                });
            }
            return null;
        } else if (fieldName === "callbackURL") {
            let authType: IFieldDefinition = context.getField("authType");
            if (authType && authType.value === "OAuth2") {
                return this.configService.getEnvironment("OAUTH_REDIRECT_URL").pipe(
                    map(data => data.value)
                );
            }
            return of(null);
        }
```

What changed:
- **Wrapper around no V2 API (`tokenStyle`).** Only the token changes, to `new Observable<any>(`; the body is unchanged (SKILL.md Step 4.6). Turning it into a plain `return` would also work, but changes when the value is delivered.
- **Wrapper around a V2 API (`callbackURL`).** `getEnvironment(this.http, K).subscribe(...)` becomes `this.configService.getEnvironment(K).pipe(map(...))`, and the `if/else` moves outside the observable. The `else` branch keeps returning an Observable (`of(null)`), as before.

---

## 5. `validate()`: removing the Save button logic

V2 controlled the Save button's visibility in `validate`. V3 deletes that branch and keeps the rest:

```ts
// V2 only, removed in V3
        } else if (fieldName === "Save") {
            vresult.setVisible(authType.value === "API Key");
            return vresult;
        } else if (fieldName === "Login") {
```

The other branches (`Login` and field visibility by auth type) are unchanged apart from imports.

---

## 6. `action()`: Login and Save kept, duplicate-name check removed

**V2** (abridged)

```ts
    action = (name: string, context: IConnectorContribution): Observable<IActionResult> | IActionResult => {
        if (name === "Login" || name === "Save") {
            return Observable.create(observer => {
                let duplicate = false;
                WiContributionUtils.getConnections(this.http, "Acme").subscribe((conns: IConnectorContribution[]) => {
                    // ... compare names, WiContributionUtils.getUniqueId(conn) !== ...getUniqueId(context) ...
                    if (duplicate) {
                        observer.next(ActionResult.newActionResult().setSuccess(false).setResult(new ValidationError("ACME-1000", "Connection name already exists")));
                        return;
                    }
                    let grantType = context.getField("grantType").value;
                    if (grantType === "Client Credentials") {
                        this.getOauthConfig(context).subscribe(config => {
                            this.createTokenRequest(config.tokenURL, "client_credentials", config).send().subscribe(rsp => {
                                AcmeConnectorService.tokenCache.set(WiContributionUtils.getUniqueId(context), lodash.assign({}, rsp.json()));
                                observer.next(ActionResult.newActionResult().setResult({ context: context, authType: AUTHENTICATION_TYPE.BASIC, authData: {} }));
                            }, err => {
                                observer.next(ActionResult.newActionResult().setSuccess(false).setResult(new ValidationError("ACME-1001", "Failed to get access token - " + err._body)));
                            });
                        });
                        return;
                    }
                    this.getOauthConfig(context).subscribe(config => {
                        observer.next(ActionResult.newActionResult().setResult({
                            context: context,
                            authType: AUTHENTICATION_TYPE.OAUTH2,
                            authData: {
                                authLoginUrl: config.authURL + "?client_id=" + config.clientId + "&scope=" + config.scope,
                                authStateQueryParam: "state"
                            }
                        }));
                    });
                });
            });
        }
        return null;
    }
```

**V3**

```ts
    action = (name: string, context: IConnectorContribution): Observable<IActionResult> | IActionResult => {
        if (name === "Login" || name === "Save") {
            let grantType = context.getField("grantType").value;
            if (grantType === "Client Credentials") {
                return this.getOauthConfig(context).pipe(
                    switchMap(config => this.createTokenRequest(config.tokenURL, "client_credentials", config).send().pipe(
                        map(rsp => {
                            AcmeConnectorService.tokenCache.set(getUniqueId(context), assign({}, rsp.body));
                            return ActionResult.newActionResult().setResult({
                                context: context,
                                authType: AUTHENTICATION_TYPE.BASIC,
                                authData: {}
                            });
                        }),
                        catchError(err => of(ActionResult.newActionResult().setSuccess(false)
                            .setResult(new ValidationError("ACME-1001", "Failed to get access token - " + (err.error ? JSON.stringify(err.error) : err.message)))))
                    ))
                );
            }
            return this.getOauthConfig(context).pipe(
                map(config => ActionResult.newActionResult().setResult({
                    context: context,
                    authType: AUTHENTICATION_TYPE.OAUTH2,
                    authData: {
                        authLoginUrl: config.authURL + "?client_id=" + config.clientId + "&scope=" + config.scope,
                        authStateQueryParam: "state"
                    }
                }))
            );
        }
        return null;
    }
```

What changed:
- **Save.** In V2, `Login` and `Save` shared one branch: the duplicate-name check, then the token request (Client Credentials) or the OAuth popup result. Only the duplicate-name check is removed. `Save` still runs the token fetch, so the V3 branch keeps `if (name === "Login" || name === "Save")`. The Save button also needs `{"name": "Save"}` in `connector.json` (§8). If a connector's Save branch did nothing but the duplicate check and return a plain result, the whole branch goes instead (SKILL.md Step 6).
- **Duplicate-name check.** Removed, together with the `getConnections` call that only fed it. Its literals (`"ACME-1000"`, the message) show as removed in check-literals; that's expected.
- **Nested subscribes.** `getOauthConfig(...).subscribe(config => request.send().subscribe(...))` becomes `getOauthConfig(...).pipe(switchMap(config => request.send().pipe(...)))`.
- **HTTP response and errors.**
  - `rsp.json()` becomes `rsp.body`.
  - `err._body` becomes `err.error ?? err.message` (here: `err.error ? JSON.stringify(err.error) : err.message`).
  - The error callback becomes `catchError(err => of(failureResult))` inside the request's own `pipe` (api-mapping §6a), so it guards only the token request, not `getOauthConfig`. Because it emits a fallback, it sits **after** the success `map`; placed before, the failure result would run through that `map` like a real response (§6a placement). The `map` only builds the result and can't throw, so nothing else is caught.
- **OAuth popup result.** The `AUTHENTICATION_TYPE.OAUTH2` result shape (`authLoginUrl`, `authStateQueryParam`) is unchanged; the V3 host still runs the popup.
- **Utilities.** `WiContributionUtils.getUniqueId(context)` becomes `getUniqueId(context)`, and `lodash.assign` becomes `assign`.

---

## 7. Helpers: `getOauthConfig`, `getAccessToken`, `createTokenRequest`

**`getOauthConfig`**

```ts
// V2
    private getOauthConfig(context: IConnectorContribution): Observable<any> {
        return Observable.zip(
            this.getSetting(context, "clientId"),
            this.getSetting(context, "clientSecret"),
            this.getSetting(context, "authURL"),
            this.getSetting(context, "tokenURL"),
            this.getSetting(context, "scope"),
            (clientId, clientSecret, authURL, tokenURL, scope) => ({
                clientId: clientId.value,
                // ...
                scope: scope.value
            })
        );
    }

// V3
    private getOauthConfig(context: IConnectorContribution): Observable<any> {
        return zip(
            this.getSetting(context, "clientId"),
            this.getSetting(context, "clientSecret"),
            this.getSetting(context, "authURL"),
            this.getSetting(context, "tokenURL"),
            this.getSetting(context, "scope")
        ).pipe(
            map(([clientId, clientSecret, authURL, tokenURL, scope]) => ({
                clientId: clientId.value,
                // ...
                scope: scope.value
            }))
        );
    }
```

`Observable.zip(a, b, (x, y) => r)` becomes `zip(a, b).pipe(map(([x, y]) => r))`. A V2 `getSetting` that wrapped one value in `Observable.create` becomes `of(...)`.

**`getAccessToken`**

```ts
// V2
        return Observable.create(observer => {
            this.getOauthConfig(context).subscribe(config => {
                this.createTokenRequest(config.tokenURL, "authorization_code", config, code).send()
                    .subscribe((rsp: Response) => {
                        if (rsp.status === 200) {
                            observer.next(rsp.json());
                        } else {
                            observer.error({ code: rsp.status, message: "Failed to get access token", details: rsp.json() });
                        }
                    }, error => {
                        observer.error({ code: error.status, message: "Failed to get access token", details: error.json() });
                    });
            });
        });

// V3
        return this.getOauthConfig(context).pipe(
            switchMap(config => this.createTokenRequest(config.tokenURL, "authorization_code", config, code).send().pipe(
                catchError(error => throwError(() => ({ code: error.status, message: "Failed to get access token", details: error })))
            )),
            switchMap(rsp => {
                if (rsp.status === 200) {
                    return of(rsp.body);
                }
                return throwError(() => ({ code: rsp.status, message: "Failed to get access token", details: rsp.body }));
            })
        );
```

This is the nested-subscribe pattern: `Observable.create` + inner `.subscribe` becomes `switchMap`, and `observer.error(x)` becomes `throwError(() => x)`. `catchError` sits directly on the request, so it handles only request failures, as the V2 error callback did; the status check after it is not caught.

**`createTokenRequest`**

Only the factory call and the return type change; the builder chain and the browser `URLSearchParams` usage are identical:

```ts
// V2
    private createTokenRequest(url: string, grantType: string, config: any, code?: string): WiProxyCORSUtils {
        // ... params = new URLSearchParams() ...
        return WiProxyCORSUtils.createRequest(this.http, url)
            .addMethod("POST")
            .addHeader("Content-Type", "application/x-www-form-urlencoded")
            .addBody(params.toString())
            .excludeHeaders(["origin"]);
// V3
    private createTokenRequest(url: string, grantType: string, config: any, code?: string): IProxyCORSUtils {
        // ... params = new URLSearchParams() ...
        return this.proxyCorsFactory.createRequest(url)
            .addMethod("POST")
            .addHeader("Content-Type", "application/x-www-form-urlencoded")
            .addBody(params.toString())
            .excludeHeaders(["origin"]);
```

Keep every V2 header, method and body exactly as it was; dropping one (for example an `Accept` header) silently changes what the endpoint returns.

---

## 8. `connector.json` changes

```diff
       "display": {
         "name": "Name",
-        "visible": true,
+        "visible": false,
         "placeholder": "Connection name"
       }
```

- **`name` field.** It's hidden in V3. Leave `required` as it was.
- **`actions`.** Keep `[{"name": "Save"}, {"name": "Login"}]`, so the buttons render. Don't remove `Save` from `actions`.
- **Version.** Bump it only if the user agrees (SKILL.md Step 6).
- **Settings, field names and category.** None of them change (`category: "Acme"`). Keep them byte-identical.

---

## 9. Checklist distilled from this example

1. Find the class via the NgModule `useClass`. `git mv` the handler onto `*.module.ts` (replacing the NgModule), keep the V2 class name, make it `export default class ... extends WiServiceHandlerContribution<IConnectorContribution>`, and delete `index.ts`.
2. Re-home imports per symbol (contrib vs core); drop Angular, `rxjs/Observable` and `lodash`.
3. Change the constructor to take `ServiceContributionContext`, store only the services used, and call `super()`.
4. Map `WiContributionUtils.*` to `configService` / `connectionService` / `getUniqueId`, and `WiProxyCORSUtils.createRequest(this.http, u)` to `this.proxyCorsFactory.createRequest(u)`.
5. Change `rsp.json()` to `.body` and `err._body` to `err.error ?? err.message`.
6. Rewrite `Observable.create`:
   - one that wraps no V2 API becomes `new Observable<any>(` with the body unchanged;
   - nested subscribes become `switchMap`;
   - error callbacks become `catchError`, placed right after the guarded request;
   - `observer.error` becomes `throwError(() => ...)`.
7. Remove the duplicate-name check. If the Save branch did nothing else, it goes, and `action()` returns `null` for unhandled names. If it does more, such as a connectivity test, keep that part (SKILL.md Step 6).
8. In `connector.json`, hide `name` and keep `Save` in `actions`. Leave the category, setting names and the Go side untouched.
