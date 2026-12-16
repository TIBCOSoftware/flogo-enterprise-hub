# Worked examples: activity and trigger (V2 → V3, merged layout)

Illustrative contributions in a category `Acme`, written in the V2 style and migrated the way the skill does it. The V3 code typechecks against `@tibcosoftware/flogo-contrib-sdk` / `@tibcosoftware/flogo-core-sdk` 3.x. Schema constants are shortened with `/* ... */`.

## 1. Trigger with no services: `trigger/ticker`

### V2: two files

`ticker.ts`
```ts
import { Injectable } from "@angular/core";
import { WiContrib, WiServiceHandlerContribution } from "wi-studio/app/contrib/wi-contrib";
import { ITriggerContribution, IFieldDefinition } from "wi-studio/common/models/contrib";
import { IValidationResult, ValidationResult } from "wi-studio/common/models/validation";
import { Observable } from "rxjs/Observable";

@Injectable()
@WiContrib({})
export class TickerTriggerService extends WiServiceHandlerContribution {
    constructor() {
        super();
    }
    value = (fieldName: string, context: ITriggerContribution): Observable<any> | any => { /* unchanged */ }
    validate = (fieldName: string, context: ITriggerContribution): Observable<IValidationResult> | IValidationResult => { /* unchanged */ }
}
```

`ticker.module.ts`
```ts
import {NgModule} from "@angular/core";
import {TickerTriggerService} from "./ticker";
import {WiServiceContribution} from "wi-studio/app/contrib/wi-contrib";

@NgModule({
    providers: [{ provide: WiServiceContribution, useClass: TickerTriggerService }],
})
export default class TickerContribModule {}
```

### V3: one file, `ticker.module.ts` (`ticker.ts` deleted)

```ts
import { Observable } from "rxjs";
import { WiServiceHandlerContribution, IValidationResult, ValidationResult } from "@tibcosoftware/flogo-contrib-sdk";
import { ITriggerContribution, IFieldDefinition } from "@tibcosoftware/flogo-core-sdk";

export default class TickerTriggerService extends WiServiceHandlerContribution<ITriggerContribution> {
    constructor() {
        super();
    }
    value = (fieldName: string, context: ITriggerContribution): Observable<any> | any => { /* body unchanged */ }
    validate = (fieldName: string, context: ITriggerContribution): Observable<IValidationResult> | IValidationResult => { /* body unchanged */ }
}
```

What changed:
- The `NgModule` wrapper is deleted, and the handler class becomes the `export default` of `*.module.ts`, named after the V2 `useClass`.
- `@Injectable()` and `@WiContrib({})` are removed.
- `extends WiServiceHandlerContribution` gains a type parameter: `ITriggerContribution`, `IActivityContribution` or `IConnectorContribution`.
- Imports are split. Handler and validation types come from `@tibcosoftware/flogo-contrib-sdk`, and model types (`I*Contribution`, `IFieldDefinition`) come from `@tibcosoftware/flogo-core-sdk`.
- `rxjs/Observable` becomes `rxjs`.
- The method bodies didn't change. Don't rewrite logic that compiles.

## 2. Activity using a connection dropdown: `activity/send`

### V2 `activity.ts` (the `activity.module.ts` was an NgModule like the one above, plus `HttpModule`)

```ts
import { Http } from "@angular/http";
import { Inject, Injectable, Injector } from "@angular/core";
import {
  IActivityContribution, IValidationResult, ValidationResult, WiContrib,
  WiServiceHandlerContribution, WiContributionUtils, IConnectorContribution
} from "wi-studio/app/contrib/wi-contrib";
import { Observable } from "rxjs/Observable";

const PAYLOAD_SCHEMA = { /* ... */ };

@WiContrib({})
@Injectable()
export class SendActivityService extends WiServiceHandlerContribution {
  constructor(@Inject(Injector) injector, private http: Http) {
    super(injector, http);
  }

  value = (fieldName: string, context: IActivityContribution): Observable<any> | any => {
    if (fieldName === "payload") {
      return JSON.stringify(PAYLOAD_SCHEMA);
    } else if (fieldName === "acmeConnection") {
      return Observable.create(observer => {
        let connectionRefs = [];
        WiContributionUtils.getConnections(this.http, "Acme").subscribe((data: IConnectorContribution[]) => {
          data.forEach(connection => {
            for (let i = 0; i < connection.settings.length; i++) {
              if (connection.settings[i].name === "name") {
                connectionRefs.push({
                  "unique_id": WiContributionUtils.getUniqueId(connection),
                  "name": connection.settings[i].value
                });
                break;
              }
            }
          });
          observer.next(connectionRefs);
        });
      });
    }
    return null;
  }

  validate = (fieldName: string, context: IActivityContribution): Observable<IValidationResult> | IValidationResult => {
    if (fieldName === "caCertificate") {
      return Observable.create(observer => {
        let transport = context.getField("transport");
        if (transport && transport.value && transport.value.toLowerCase() === "tls") {
          observer.next(ValidationResult.newValidationResult().setVisible(true));
        } else {
          observer.next(ValidationResult.newValidationResult().setVisible(false));
        }
        observer.complete();
      });
    }
    return null;
  }
}
```

### V3 `activity.module.ts` (the `git mv` of `activity.ts`; this is what the skill produces)

```ts
import { Observable } from "rxjs";
import { map } from "rxjs/operators";
import { IActivityContribution, IConnectorContribution } from "@tibcosoftware/flogo-core-sdk";
import {
  WiServiceHandlerContribution, IValidationResult, ValidationResult,
  ServiceContributionContext, ConnectionService, getUniqueId
} from "@tibcosoftware/flogo-contrib-sdk";

const PAYLOAD_SCHEMA = { /* ... */ };

export default class SendActivityService extends WiServiceHandlerContribution<IActivityContribution> {
  private connectionService: ConnectionService;

  constructor(context: ServiceContributionContext) {
    super();
    this.connectionService = context.connectionService;
  }

  value = (fieldName: string, context: IActivityContribution): Observable<any> | any => {
    if (fieldName === "payload") {
      return JSON.stringify(PAYLOAD_SCHEMA);
    } else if (fieldName === "acmeConnection") {
      return this.connectionService.getConnections("Acme").pipe(
        map((data: IConnectorContribution[]) => {
          let connectionRefs = [];
          data.forEach(connection => {
            for (let i = 0; i < connection.settings.length; i++) {
              if (connection.settings[i].name === "name") {
                connectionRefs.push({
                  "unique_id": getUniqueId(connection),
                  "name": connection.settings[i].value
                });
                break;
              }
            }
          });
          return connectionRefs;
        })
      );
    }
    return null;
  }

  validate = (fieldName: string, context: IActivityContribution): Observable<IValidationResult> | IValidationResult => {
    if (fieldName === "caCertificate") {
      return new Observable<any>(observer => {
        let transport = context.getField("transport");
        if (transport && transport.value && transport.value.toLowerCase() === "tls") {
          observer.next(ValidationResult.newValidationResult().setVisible(true));
        } else {
          observer.next(ValidationResult.newValidationResult().setVisible(false));
        }
        observer.complete();
      });
    }
    return null;
  }
}
```

What changed:
- The class keeps its V2 name and becomes the `export default`.
- The constructor no longer takes Angular `Injector` or `Http`. It takes `ServiceContributionContext` and stores only the services it uses, then calls `super()` with no arguments.
- `WiContributionUtils.getConnections(this.http, cat)` becomes `this.connectionService.getConnections(cat)`. It returns an Observable, so the `Observable.create` + nested `.subscribe` wrapper becomes `.pipe(map(...))`. **The V2 loop body moves into `map` unchanged**: it still skips connections without a `name` setting, and the `unique_id`/`name` item shape is identical.
- `WiContributionUtils.getUniqueId(conn)` becomes `getUniqueId(conn)` from `@tibcosoftware/flogo-contrib-sdk`.
- The `validate` `Observable.create(` wraps no V2 API, so only the token changes, to `new Observable<any>(`. The body is unchanged. `Observable.create` must never remain.
- The connection category string (`"Acme"`) is never changed.

> A hand migration might go further: rewrite the loop as `data.map(...)` (which would also list connections without a name) and turn the `validate` block into plain returns. Both work. The skill prefers the version above because it keeps behaviour identical and the diff small.

## 3. Empty or dead handlers

If a V2 handler only returns `null` from every method, or is commented out or deprecated, **delete its `.ts` files** and don't create a `*.module.ts`. The platform falls back to the descriptor. Never leave a `*.module.ts` without a default export.
