---
name: migrate-flogo-ext-2x-to-3x
description: Migrate a Flogo contribution (connector) UI from V2 (Angular 2 + wi-studio, Gulp/Babel/npm) to V3 (@tibcosoftware/flogo-contrib-sdk + flogo-core-sdk, Vite, pnpm). Rewrites TypeScript handlers into merged *.module.ts files, replaces legacy tooling, and applies V3 descriptor conventions. Works on a full repo or on standalone activity/trigger/connector folders. First checks whether migration is needed at all, and stops with "no changes required" if there is no V2 UI code and no legacy flogo-lib Go. Go code is not changed, except two optional, user-approved steps (porting legacy flogo-lib Go code to project-flogo/core, and updating the project-flogo modules in go.mod).
---

# Migrate a Flogo Contribution from V2 to V3

Converts a V2 Flogo contribution repo into the V3 project shape. The changes are almost entirely in **TypeScript UI handlers** and **build tooling**. Go code and activity/trigger descriptors stay as they are.

## Usage

```bash
/migrate-flogo-ext-2x-to-3x            # run from the root of the contribution repo, on the V2 branch
```

## Reference files

Read these before Step 4. They hold the exact rewrites. If the references and this file ever disagree, this file wins.
- `references/api-mapping.md` (always): V2 → V3 imports, class shape, context services, RxJS 5→6, Angular-isms, anti-patterns, STOP list.
- `references/example-activity-trigger.md` (always): before/after for a trigger with no services and an activity with a connection dropdown.
- `references/example-connector.md` (only if there's a connector): before/after for a connector, including OAuth and the Save button.
- `templates/`: config files to copy, with `{{PLACEHOLDERS}}` to fill in.
- `references/go-flogo-lib-to-core.md` (only for Step 7a): flogo-lib → project-flogo/core Go mapping for activities, triggers, logging, metadata, tests and `go.mod`.
- `scripts/check-literals.mjs`: Step 7 check that string and regex literals survived the migration unchanged.

## Ground rules

1. **Never change Go code**, `go.mod`/`go.sum` or `vendor/`. The UI migration needs no Go changes. The only exceptions are the optional Step 7a (legacy flogo-lib port) and Step 7b (project-flogo module update), each done only if the user agrees.
2. **Never rename anything persisted or referenced.** Keep field names (even misspelled ones), descriptor `ref`s, the connection `category`, Go import paths, `GetConnection()` return types and stored values such as `"conn://" + <id>`. Other repos and existing user apps depend on them.
3. **Preserve behaviour.** Port the logic and change only the API calls. Don't refactor working code beyond what the V3 APIs require.
4. **Platform-internal services are out of scope** (see the STOP list in Step 1). Don't port or emulate them; flag them.
5. If the user asks you to commit, keep commits reviewable: tooling in one commit, TypeScript per contribution or all together, then descriptors, then Step 7a, then Step 7b.

---

## Pre-check: is a migration needed?

Run this first, in both modes. It is read-only: don't create a branch, back up, install, or require a clean `git status` yet.

1. **Find the contributions:** every folder holding `activity.json`, `trigger.json` or `connector.json` (repo mode: under `src/app/<Category>/`). Skip `node_modules/`, `dist/` and `*.v2-backup/`.
2. **UI check.** List the `.ts` files in those folders, ignoring `*.spec.ts`. A contribution has **V2 UI** if any of its `.ts` files matches the Step 7 forbidden-import grep (`@NgModule`, `@angular/`, `wi-studio`, `@WiContrib`, `@Injectable`, `WiContributionUtils`, RxJS 5 paths, `Observable.create`, ...). It has **no UI** if it has no `.ts` and no UI `.js` at all; the descriptor alone drives the 3.x UI. If it has **compiled `.js` but no `.ts`** (a packaged contribution), grep the `.js` for `@angular`, `wi-studio`, `NgModule` and `System.register`. A match is compiled V2 UI, which can't be migrated without its source: ask the user for the `.ts` files (see "Compiled V2 UI without source" in step 4). Don't call it "no changes needed". `.js` that imports `@tibcosoftware/flogo-contrib-sdk` and has no V2 matches is already V3. It is **already V3** if its `.ts` files have no matches and it has exactly one `*.module.ts` with an `export default class` that extends `WiServiceHandlerContribution` and imports from `@tibcosoftware/flogo-contrib-sdk`. The same shape importing from the older `@tibco/flogo-contrib-sdk` or `@tibco/flogo-core-sdk` is **V3 on the old scope**: it needs only the scope rename in the "V3 on the old scope" outcome below. Treat any other shape as V2 UI and show it to the user.
3. **Go check.** Grep the `.go` files and any `go.mod` for `github.com/TIBCOSoftware/flogo-lib` and `github.com/TIBCOSoftware/flogo-contrib`. A match means the Go code is legacy and Flogo 3.x can't run it.
4. **Decide:**
   - **Nothing found** (every contribution is "no UI" or "already V3", and no legacy Go): **stop**. Migrate nothing, and report:
     > This custom contribution does not require any changes to work in Flogo 3.x.

     Add a table: contribution, type, UI status (`no TypeScript` / `already V3`), Go status (`project-flogo/core`).

     **`contribution.json` is the one file this path may change**, and only with the user's agreement. The 3.x app builder needs both `version` and `tag` (`guide/building-custom-contributions-3x.md` §4.1); without them the contribution loads in the designer, but the app build fails with `Error parsing build output`.
     - Repo mode: if `tag` is missing, ask the tag question from Step 6. On **Yes** (CI adds it), change nothing. On **No**, add `"tag": "<version>"` right after `version` and nothing else (ask for `version` too if it's missing). Then the report says: "No migration needed. Added `tag` to `contribution.json`, which the 3.x app build requires."
     - Folder mode: apply the F3 `contribution.json` rules (add `tag`, create the file, or print it for loose folders). No backup is needed for that one change.

     Then list, as information only:
     - V2 build leftovers that are now unused (e.g. `gulpfile*.js`, `package-lock.json`, `karma.conf.js`); removing them is optional cleanup.
     - That updating the project-flogo modules (Step 7b) is available on request, **only** if a `go.mod` in the input requires `github.com/project-flogo/*` modules directly.
     - Next steps: guide §7–8 to package the contribution and load it in the 3.x VS Code extension.
   - **Compiled V2 UI without source** (a contribution whose only UI is compiled V2 `.js`, and the user can't supply the `.ts`): **stop and change nothing.** Report it as **blocked**, not as "no changes needed". The 3.x designer loads the `*.module.js` next to a descriptor, so this V2 file breaks that contribution's UI in 3.x. Offer three options and let the user choose:
     1. supply the `.ts` source and rerun the skill;
     2. delete the compiled `.js`, so the descriptor alone drives the UI. Any V2 UI behaviour (dropdown values, show/hide, validation) is lost; describe what the compiled code appears to do so the user can judge; or
     3. keep it as it is for now (the default). Nothing changes, and the contribution stays blocked for 3.x.

     Delete the file only if the user picks option 2. Report every other contribution in the input as usual, and apply the `contribution.json` rules from "Nothing found". If the user supplies the `.ts`, treat that contribution as V2 UI.
   - **Only legacy Go found** (no V2 UI): the UI needs no migration. **First ask** whether to port the Go code (Step 7a), before creating a branch or backup.
     - **Declined:** change nothing. Report that the legacy Go code is what stops this contribution from running on 3.x, and point to `references/go-flogo-lib-to-core.md`. Apply the `contribution.json` rules from "Nothing found".
     - **Agreed:** repo mode runs Step 0, the Step 1 STOP scan, Step 7a, the Step 6 `contribution.json` questions (version bump and `tag`), Step 7b by its own rules, and Step 8. Defaults on this path: ask the `tag` question as in "Nothing found", and don't bump the version unless the user asks (the Go port is not a UI migration). Steps 2–5 and the TypeScript parts of Step 7 are skipped. Folder mode follows F0 step 3.
   - **V3 on the old scope** (no V2 UI, but a `.ts` or `package.json` still names `@tibco/flogo-contrib-sdk` or `@tibco/flogo-core-sdk`): the code is V3, but the SDK packages now live under `@tibcosoftware/*`. Say so and ask before changing anything. On agreement, rename `@tibco/flogo-` to `@tibcosoftware/flogo-` in the `.ts` imports, the `package.json` dependencies and the Vite `externalLibs`, which must end up exactly `externalLibs: [/^@tibcosoftware\//, /^rxjs$/, /^rxjs\/operators$/]` (replace the whole array in one exact-string edit; escaping `\/` through `node -e` or `sed` mangles it, so use a script file or the editor tool); replace the whole old `@tibco:registry=...` line in `.npmrc` (whatever its URL) with `@tibcosoftware:registry=https://npm.pkg.github.com`, or add it if there is none, and leave the token line untouched. Edit it without displaying the file (an exact-string replace in a script, or `sed` that prints nothing), because a developer may keep a real token there. Confirm with a count only, e.g. `grep -c '^@tibcosoftware:registry=https://npm.pkg.github.com$' .npmrc` (expect 1) and `grep -c '@tibco:registry' .npmrc` (expect 0); delete the lockfile so it regenerates. Apply the `contribution.json` rules from "Nothing found" (add `tag` only; do not ask about a version bump). Then verify with `pnpm install`, `pnpm typecheck`, `pnpm compile`, and grep that no `@tibco/` remains in `src/`, `dist/`, `package.json`, the Vite config and `.npmrc`. The final report states: scope renamed, tag decision, verification results and the next steps. Repo mode needs only Step 0 points 1-4 (clean tree, branch); skip the Go baseline, since Go is not touched. Folder mode snapshots first, as in F0. Other `@tibco/*` packages (anything that isn't `flogo-contrib-sdk` or `flogo-core-sdk`) are not renamed; list them for the user.
   - **V2 UI found** in any contribution: continue with the full migration below. List the contributions that need no UI changes in the Step 1 inventory, and leave them untouched.

## Mode selection

Decide which mode applies after the pre-check and before Step 0:

- **Repo mode:** the input is a repo with `src/app/<Category>/contribution.json`. Follow Steps 0–8 below.
- **Folder mode:** anything else that contains contribution descriptors (`activity.json`, `trigger.json` or `connector.json`) with no project tooling and (often) no git. That covers loose contribution folders, a bare `<Category>/` folder (even one with a `contribution.json`), or a zip extract of either. External contributors often have only this. Follow **"Folder mode"** at the end of this file. It reuses Steps 1, 4, 5 and 6 and replaces the rest.

If the input mixes both (e.g. a repo where some folders were copied in by hand), use repo mode.

## Step 0: Preconditions

1. `git status` must be clean. If it isn't, stop and ask the user.
2. Find the contribution root `src/app/<Category>/`, which contains `contribution.json`. Set `CATEGORY` to the folder name, e.g. `MyService`.
3. Read `CATEGORY` from `contribution.json` → `"category"` (not `"name"`, which is a display title) and confirm it matches the folder. Read `VERSION` from `contribution.json` → `"version"`.
4. Create a working branch from the V2 branch, for example `git checkout -b v3/migrate`, unless the user is already on one they want to use. Ask the user for the branch name if their repo has a convention.
5. **Go baseline:** run `cd src/app/<Category> && go vet ./... ; go build ./... ; go test ./...` on the untouched V2 code and record which packages fail. Step 7 compares against this list. Failures that already exist (old tests, tests that need live credentials, new `go vet` checks) are reported, not fixed. If the baseline can't even build because of the environment (e.g. "inconsistent vendoring"), record that, then also try `-mod=readonly` and use whichever works for both baseline and verification. If it still fails because `go.mod` or `go.sum` would need updating, don't use `-mod=mod` in the repo: it rewrites those files. Either run the baseline and the Step 7 checks in a throwaway copy of `src/app/<Category>` (where `-mod=mod` is safe), or report Go as **not verified**. Never change `go.mod`, `go.sum` or `vendor/` in the repo at this point.

## Step 1: Inventory and STOP scan

Build an inventory and **show it to the user before changing anything**.

**Contributions:** list every folder under `src/app/<Category>/{activity,trigger,connector,connection}/*` that has a descriptor (`activity.json`, `trigger.json` or `connector.json`).

**Handler files.** For each contribution, find its V2 Angular module (`*.module.ts` containing `@NgModule`) and read `useClass: X` to see which class and file is the handler. File names vary (`activity.ts`, `fooHandler.ts`, `connector.ts`, `trigger.ts`), so don't guess them.

**Helper TypeScript files.** Find any other `.ts` in the contribution folder that the handler imports (e.g. `*.schema.services.ts`, `*.jsonschema.ts`, `util.ts`). They are migrated too (Step 5).

**STOP scan.** Grep the TypeScript and descriptors for the patterns below. If any match, **list them and ask the user how to proceed**. Don't migrate those parts automatically.

| Pattern | Meaning |
|---|---|
| Imports from `wi-studio/app/contrib/wi-contrib-internal`, `createInternal*` request calls, any V2 service with no export in `@tibcosoftware/flogo-contrib-sdk`, Swagger/OpenAPI spec parsing through a platform service | Platform-internal service; not available to external contributions |
| `"supplement": true` in `contribution.json`, a `supplement/` folder, cgo/native libraries | Native-library packaging; needs manual review |
| A descriptor's own `ref` that doesn't start with the `go.mod` module path, or a request to change the Go module path | Go module relocation decision; out of scope, so don't relocate. The TS and tooling migration **continues**. An `oldref` inside `contribution.json` `compatibility.refs` is **not** a hit; leave it |
| The connector is used by **other repos** (e.g. AWS, Google connections). You can't see this from inside one repo, so ask the user if the connector is a common service | Shared connection provider. Migrate the TS normally, but never change its category, Go import path or `GetConnection()` type. Note it in the report |
| Activities use a connection **from another repo** (`getConnections("<OtherCategory>")`, that repo in `go.mod`) | Shared connection consumer. Keep the category string and Go code unchanged, and note it in the report |
| Module-level **mutable** state filled at runtime with connections or settings (e.g. `let connMap = {}` written inside handlers) | Breaks in V3; must be rewritten (see api-mapping "Anti-patterns"). Module-level constants and schema objects that are never reassigned are fine |
| Go code or tests importing `github.com/TIBCOSoftware/flogo-lib` or `.../flogo-contrib` | Legacy pre-`project-flogo/core` Go; Flogo 3.x can't run it. Continue the UI migration, then offer Step 7a to port it |
| `.gitmodules` | Submodules; ask whether still needed. If the entry exists but no submodule is checked in (`git ls-files -s` shows no mode `160000` entry), just remove the stale `.gitmodules` entry |

## Step 2: Remove legacy tooling

Delete each of these **if present**, searching the whole repo with `git ls-files` because copies can sit in subfolders. Missing files are fine; some V2 branches were already partly cleaned.

- **Build:** `gulpfile*.js`, `.babelrc`, and other scripts or configs that only drive the V2 Gulp/Babel build or zip the contribution for the 2.x platform (any directory)
- **Deploy:** scripts that deploy the contribution to a 2.x environment (any directory). If you aren't sure a script is V2-only, list it and ask
- **Lint and editor:** `tslint.json`, `.eslintrc*`, `.editorconfig`
- **Lockfiles:** `package-lock.json`, `yarn.lock`, `yarn-error.log`
- **Angular/Karma/Protractor test harness:** `karma.conf.js`, `karma-test-shim.js`, `test-setup.sh`, `protractor.conf.js`, `proxy.conf.ts`, `.angular-cli.json`, `e2e/`, `mochaTests.sh`, `runtimeTests.sh`, all `*.spec.ts`
- **Everything under `src/` outside `src/app/`:** `index.html`, `systemjs*.js`, `browser-test-shim.js`, `style(s).css`, `testing/`, `tsconfig*.json`, `main.ts`, `polyfills.ts`, `environments/`, `typings.d.ts`, `favicon.ico`, `test.ts`, `tests/`
- **Angular CLI app scaffold under `src/app/`** (not inside `<Category>`): `app.component.*`, `app.module.ts`
- A committed `dist/`
- `index.ts` barrel files inside contribution folders
- **Compiled V2 JavaScript next to migrated sources:** for every handler, wrapper, helper or barrel `.ts` that Steps 4–5 migrate or delete, remove the generated `.js` and `.js.map` with the same base name (e.g. `activity.js` beside `activity.ts`). The packaging commands in the guide copy stray `.js` files into `dist` after compiling, which would overwrite the fresh V3 modules or bring back deleted empty handlers. Delete only generated output (a same-named `.ts` exists or existed, or the file ends with a `//# sourceMappingURL=` line); keep unrelated hand-written JavaScript.
- A CI-scripts submodule that only served the V2 build, if the user agreed in Step 1: `git rm` the submodule path if it is checked in, and remove its `.gitmodules` entry

Use `git rm` for deletions.

**Keep** everything else the user owns: Go code and tests, descriptors, icons, `model_*.txt`, docs, `.gitignore` and CI files. Don't edit them. In the final report, flag docs that still describe Gulp or Angular, and any CI workflow that builds the UI (calls `gulp` or another V2 build command, or hands off to an external build action), since its UI build step must change to `pnpm install`, `pnpm typecheck`, `pnpm compile`.

**Ask** about a root-level `tests/` folder (old Grunt/Protractor/Playwright e2e suites). By default keep it and list it in the report as a legacy item.

## Step 3: Add V3 tooling from `templates/`

Copy each template to the repo root and fill in the placeholders. The V2 root `package.json` and `tsconfig.json` are **replaced**, not merged; carry over only what the table says. Write templates and shell scripts with LF line endings, and keep the existing line endings of files you only edit.

| Template | Placeholders |
|---|---|
| `package.json` | `{{REPO_NAME}}` = the repo name from the existing `package.json` `name` (strip a trailing `.git`), else the git remote URL, else the folder name (worktree or clone folder names may carry suffixes). `{{LICENSE}}` comes from the existing package.json; if V2 had none, delete the `license` line, since the package is `private`. Carry over V2 `description` (if non-empty) and `repository`. Merge in **runtime** libraries only if a migrated `.ts` file really imports them (e.g. `jose`, `generate-schema`); drop V2 dependencies that nothing imports. Drop all Angular, wi-studio, Gulp, Babel, Karma, webpack and rollup packages. |
| `tsconfig.json` | none |
| `vite.config.mjs` | `{{CATEGORY}}` |
| `.npmrc` | none. Copy it as-is and never print it. `ls` and `cp *` skip dotfiles, so copy the folder with `cp -a <skill-dir>/templates/. <dest>/`. The contributor sets `NPM_AUTH_TOKEN` in their environment (or has the registry and token in a user-level npm/pnpm config). **Never write a token into the file.** |
| `Makefile` | `{{REPO_NAME}}`, `{{CATEGORY}}`. If a Makefile exists, ask before replacing it. |

`lodash` becomes `lodash-es` with named imports only. Remove the template's `lodash-es` dependency if no migrated file imports it. Vite fails the build on `lodash` or `import * as _ from "lodash-es"`. Only `@tibcosoftware/*` and `rxjs` are external, so `lodash-es` and other runtime libraries get bundled into the module output. That's expected.

Then run `pnpm install` (needs `NPM_AUTH_TOKEN`). The SDK typings in `node_modules/@tibcosoftware/flogo-contrib-sdk` and `node_modules/@tibcosoftware/flogo-core-sdk` are the source of truth for any API not covered in `api-mapping.md`.

## Step 4: Migrate each handler to `*.module.ts` (merged layout)

For every contribution with a UI handler, follow `references/api-mapping.md` and the examples.

> **Tip for repetitive code:** when the same V2 block repeats many times (e.g. 18 near-identical request branches), use exact-string replace-all edits per distinct variant. Don't rewrite the file.
>
> **Never retype or regenerate handler code.** Move the file, then make small targeted edits. Writing TypeScript through `echo`, heredocs, `sed` or a full-file rewrite silently changes escape sequences: in one test, `'\\.'` in a regex string became `'\.'`, which changes runtime behaviour and still compiles. Method bodies and string literals must stay byte-for-byte identical unless an API change requires otherwise.

1. Move the V2 handler file (named by `useClass`) onto the module file, so git records a rename:
   ```bash
   git rm -q <dir>/<name>.module.ts          # the V2 NgModule wrapper
   git mv <dir>/<handler>.ts <dir>/<name>.module.ts
   ```
   Keep the existing `*.module.ts` file name; only its suffix matters to the platform. Then edit only the parts listed below.
2. `export default class <V2 class name> extends WiServiceHandlerContribution<IActivityContribution | ITriggerContribution | IConnectorContribution>`. Pick the type parameter from the descriptor: activity, trigger or connector. If a V2 method's `context` parameter annotation conflicts with it (e.g. a trigger annotated `IActivityContribution`), change only that annotation to match.
3. Remove `@WiContrib(...)`, `@Injectable()` and all `@angular/*` imports. Delete commented-out legacy imports (e.g. `// import ... from "rxjs/observable/..."`) too, since they trip the Step 7 grep. Use one import statement per package (`@tibcosoftware/flogo-contrib-sdk`, `@tibcosoftware/flogo-core-sdk`, `rxjs`, `rxjs/operators`).
4. Constructor:
   - If it uses no services, use `constructor() { super(); }`. Keep any other constructor statements (e.g. `this.category = "X";`) after `super()`.
   - Otherwise use `constructor(context: ServiceContributionContext) { super(); this.connectionService = context.connectionService; ... }`, storing only the services the **final** code uses (after the Step 6 Save removal): `connectionService`, `proxyCorsFactory`, `configurationService`, `modelService`/`appModelService`.
5. Rewrite the imports and API calls using the tables in `api-mapping.md`: `WiContributionUtils.*`, `WiProxyCORSUtils.*`, `rsp.json()`, RxJS 5 operators, lodash.
6. Keep `value`, `validate` and `action` signatures and logic, including context parameter types such as `IContributionTypes` and their casts. **No `Observable.create` may remain; it is deprecated.**
   - If it wraps a V2 API call or a nested `.subscribe`, it becomes `pipe(...)` on the V3 service Observable, with the original loop or logic moved inside unchanged.
   - Every other `Observable.create(` becomes `new Observable<any>(`, a token-only change with the body kept byte-for-byte. The `<any>` is needed so the result type-checks as `Observable<IValidationResult>` and similar.

   **Avoid `.subscribe` as much as possible.** Handlers and helpers return Observable chains; the platform subscribes. Rewrite each `.subscribe` into `pipe` operators (`map`, `switchMap`/`mergeMap`, `forkJoin`, `tap`, `catchError`) per `api-mapping.md` §6a, moving the callback logic into the operator unchanged. Keep a `.subscribe` only when removing it would change behaviour, i.e. a fire-and-forget call in a method that can't return an Observable. List every remaining `.subscribe` in the report with a reason. Port other V2 code as-is, even if it looks odd: calls whose result is unused, `console.log`, `setError(...)` without `setValid(false)`, checks for action names the descriptor doesn't declare, unused fields. Keep the V2 class name.
7. The old handler file is gone after the `git mv`. Delete any `index.ts` barrel.
8. Helper files (Step 5) follow the same `Observable.create` and `.subscribe` rules.
9. If the handler is empty (all methods return `null`), commented out or deprecated, **delete it and don't create a module file** (see the example). If that leaves no `.ts` input in the repo (every handler empty and no helpers), skip `pnpm install`, `typecheck` and `compile` everywhere (Step 3, Step 7 and F4 in folder mode), but still add the Step 3 tooling files so later TypeScript builds work: TypeScript fails with no inputs and the Vite build has no entries. Report the category as **descriptor-only** and say the UI checks were skipped for that reason.
10. Connectors: apply the Save-button and validation conventions in `api-mapping.md` → "Connector conventions" and `example-connector.md`.

## Step 5: Migrate helper TypeScript files

Helper classes that V2 handlers called with Angular `Http` (e.g. `static fetch(http: Http, ...)`) now take a `ProxyCorsFactory`, and the handler passes `this.proxyCorsFactory`. Apply the same response, RxJS and lodash rewrites inside them. Keep pure data files such as `*.jsonschema.ts` and only fix their imports. Keep helpers as separate files; Vite builds every `.ts`, and that's fine.

## Step 6: Descriptor conventions (JSON only, no Go)

In each `connector.json`:
- Keep `{"name": "Save"}` in `"actions"`; it renders the Save button.
- In TypeScript, remove **only the duplicate-connection-name check**: the `getConnections` loop comparing names, and its `"Connection name already exists"`-style error.
  - **Keep every other part of the Save branch** in `action()` and `validate("Save")`, such as connectivity tests (e.g. a schema-registry reachability check), token fetches, readonly toggling and building the result. That logic is real behaviour.
  - If the Save branch did nothing but the duplicate check and return a plain result (e.g. an `ActionResult` with `AUTHENTICATION_TYPE.BASIC` and empty `authData`), remove the branch, and `action()` returns `null` for `"Save"` (if Save was its only branch, the body becomes `return null;`). Delete class members and module functions used only by the check; keep exported symbols and constructor statements. The `"Save"` literal then shows as removed in check-literals; that's expected.
  - Keep other actions such as Login or Test.
  - In the report, flag any kept Save logic that does network calls. Moving such a check to a separate `Test` action keeps Save fast; suggest it, but don't do it.
- If the connection-name setting is exactly `name` (lowercase), set `"display": {"visible": false}`, which is the V3 convention. If it has another name (e.g. `Name`, often the `keyfield`), leave it visible and unchanged, and report it; renaming a setting breaks saved apps. Leave its `required` flag as it is. Do this **only if no remaining TypeScript reads the `name` field**. If kept Save or validate logic still reads it, leave it visible.
- Leave `"keyfield"` unchanged, even when it points at the now-hidden `name` field.

In `contribution.json`, ask the user these questions together:
1. **Version:** bump `version` to the 3.x line (e.g. `1.2.2` → `3.2.2`)? Grep for the old version in other files. If a CI properties file repeats it (e.g. `VERSION=1.2.2`), offer to update that line in the same change, because a CI check that compares the two would otherwise fail. List any other file that repeats it, but don't edit it. Don't count the root `package.json` `version` (it comes from the template and is independent), descriptor `version`s, lockfiles or `go.sum`. If that CI properties file or the workflow also selects which UI build runs (e.g. a flag that switches between a V2 and a V3 build), list it in the report as a required CI change; edit it only if the user asks. If none is found, say so and ask the user to confirm that their CI runs `pnpm install`, `pnpm typecheck` and `pnpm compile` for the UI build.
2. **Tag:** the 3.x app builder needs both `version` and `tag` in `contribution.json` (guide §4.1). If `tag` is already present, don't ask the question below. Instead, if the version is being bumped and `tag` still holds the old version (e.g. `1.2.2` or `1.2.2-b05`), offer to set it to the new version in the same edit (default yes); otherwise the packaged contribution would report the old tag. Leave any other existing `tag` as it is. If `tag` is missing, ask: "Does your CI pipeline write `tag` into the packaged `contribution.json` at build time?"
   - **Yes** (typical for repos built by a shared CI pipeline: a CI properties file and a workflow that hands off to an external build action): don't add `tag` to the source. The pipeline overwrites it with the exact build tag, so a value in source would only go stale. Tell the user that when they package by hand for a local test, they add `tag` to the **packaged copy** only.
   - **No** (the user builds and packages it themselves, the usual case for external contributors): add `"tag": "<version>"` right after `version`. Say that `tag` must be updated with every version bump; a build suffix such as `3.2.2-b01` is fine.

   Default to **no** if the repo has no CI workflow, otherwise suggest **yes**, but always ask.

Don't change the `version` inside `connector.json`, `activity.json` or `trigger.json`, and change nothing else in any descriptor.

## Step 7: Verify

Run these and fix failures, without changing Go code:

```bash
grep -rnE "wi-studio|@angular/|rxjs/(Observable|add/|observable/)|from ['\"]lodash['\"]|WiContributionUtils|WiProxyCORSUtils|@NgModule|@WiContrib|@Injectable|Observable\.create|Observable\.throw\b" src/app --include=*.ts   # must be empty
pnpm install          # needs NPM_AUTH_TOKEN with read:packages access to the GitHub Packages registry; if missing, report and skip the next two
pnpm typecheck
pnpm compile          # emits dist/<path under src/app/<Category>>/<name>.module.js, e.g. dist/activity/get/activity.module.js
cd src/app/<Category> && go vet ./... ; go build ./... ; go test ./...
```

Don't run `go fmt`. It rewrites Go files, which ground rule 1 forbids. `make` is often missing on Windows, so run the Go commands directly. Compare Go results with the Step 0 baseline. Only **new** failures count against the migration, and since Go isn't touched there should be none. If the baseline cannot finish in about 10 minutes (very large dependency trees), stop it and report Go as not verified. Go is untouched, so this does not block the migration. A cold module cache can need several minutes just to download dependencies, so run `go mod download` first (it is not timed) and start the 10 minutes after it.

**Check string literals mechanically** for every migrated handler and helper:

```bash
git show HEAD:<dir>/<v2-handler>.ts > /tmp/v2.ts      # folder mode: use <folder>.v2-backup/<v2-handler>.ts
node <skill-dir>/scripts/check-literals.mjs /tmp/v2.ts <dir>/<name>.module.ts
```

On Windows (Git Bash), give `node` `C:/...` paths (`cygpath -m`), and write the V2 copy under the repo (e.g. `.v2tmp.ts`) rather than `/tmp`. Delete it straight after the check: `pnpm typecheck` includes every `.ts` in the repo and fails on V2 code. The script exits non-zero and lists every string, regex or template literal that was removed or added. It counts duplicates and ignores comments and import specifiers. Each one must be explained by a rule in this skill, e.g. the removed duplicate-name message, or debug `console.log` text that only printed a removed connection cache. Restore anything else exactly. This catches escape-sequence corruption (`'\\.'` → `'\.'`) that typecheck and compile miss.

**Review every handler diff (required: `check-literals` covers literals only, not logic).** After `git add`, diff the V2 handler against the new module directly: `git diff -w HEAD:<dir>/<v2-handler>.ts :<dir>/<name>.module.ts` (no `--cached`; git's rename detection usually pairs the module with the old NgModule instead). Each hunk must be one of: imports, decorators, class declaration, constructor and service fields, an API call rewrite from `api-mapping.md`, an RxJS rewrite, or the Save-branch removal. Any change inside a string literal, regex or unrelated logic is a defect; restore the V2 text.

Line endings: if `core.autocrlf=true` or the V2 files are CRLF (check with `git ls-files --eol`; `grep` for `` is unreliable in Git Bash), do not convert files you edit. Use exact-replacement edits rather than `sed -i`, which can rewrite line endings.

Run `grep -rn "\.subscribe(" src/app --include=*.ts` (in folder mode, against the folders). Every hit must be either rewritten or justified in the report.

Check that every contribution with a UI has exactly one `*.module.ts` with an `export default class`. When the user commits, the generated `pnpm-lock.yaml` goes in together with `package.json`.

## Step 7a: Optional: port legacy flogo-lib Go to project-flogo/core

Only if Step 1 found `github.com/TIBCOSoftware/flogo-lib` or `.../flogo-contrib` imports, Step 7 passed (or there was no TypeScript), and the user agrees. Read `references/go-flogo-lib-to-core.md` first; it's the mapping to follow.

1. **Scope:** list every `.go` file importing flogo-lib or flogo-contrib, including tests. Ports run per package; a package is done only when none of its files import them.
2. **Keep the descriptor byte-identical**, including its `ref`. Never move `inputs` to `settings` or redesign the activity, even if a public port of the same activity did. Core finds an activity by its Go package path, so the `ref` must equal the path the code will live at. If it doesn't (no `go.mod` to compare with, or a `ref` under a repo the user doesn't own, such as `github.com/TIBCOSoftware/flogo-contrib/...`), report it as the Step 1 relocation STOP item and keep going with the code.
3. **Edit in place** with targeted edits (no retyping), following the reference: imports, registration in `init()` (no factory, so the shared-instance behaviour stays), a `metadata.go` with `Input`/`Output`/`Settings` structs whose `md` tags match the descriptor exactly, `coerce.ToX` where V2 type-asserted an input, the `SetOutput` error, logger, and tests.
4. **`go.mod`:** follow reference §8. If there's no `go.mod`, don't create one in the user's tree; verify in the throwaway module (next step).
5. **Verify:**
   - With a `go.mod`: `go vet ./... ; go build ./... ; go test ./...`. The ported packages must now build, and their migrated tests must pass except tests that need live services or missing fixtures (report those; use `-run`/`-skip` to see the rest if one panics). Nothing else may get worse than the Step 0 baseline. Fixing a compile error can expose an older vet or test failure; show it predates the port (e.g. run `go vet` with the ported test file moved aside) and report it.
   - Without one: copy the package's `.go` files **plus its descriptor and any test fixtures** to `$VERIFY/go/<pkg>/` (`VERIFY=$(mktemp -d)`), run `go mod init verify && go mod tidy` in `$VERIFY/go`, then vet, build and test there, and delete `$VERIFY`. For a baseline, do the same once with the V2 files against flogo-lib v0.5.9 (`go get github.com/TIBCOSoftware/flogo-lib@v0.5.9`); failures there aren't the port's fault. Flag third-party Go libraries with no release in years.
   - Run `check-literals.mjs` on every ported `.go` file against its V2 version; for a new file such as `metadata.go`, compare against an empty file. Every difference must be explained (e.g. the removed JSON-metadata reading helper in a test, or the new `md` tags).
6. Report behaviour that changes only on invalid or missing input (e.g. a bare `.(string)` that used to panic now yields `""`), and docs that still tell users to install from a legacy path.
7. If something can't be ported by the table (e.g. a flogo-lib API not listed, `GetInitValue`, custom trigger runners), leave that package unported, restore its files, and report it.

In folder mode, run this after F4 (or straight after F1 if there is no V2 UI, as F0 says), build the V2 baseline as in point 5, using the F0 backup as the V2 version, and verify as in point 5. Don't run `go fmt`; if removing a struct field misaligns its neighbours, fix only those lines by hand. The read-only `gofmt -l` / `gofmt -d` are fine as a check; report anything they flag that the V2 files already had. Don't add `-race`; old tests often race on their own counters.

## Step 7b: Optional: update project-flogo modules

Do this only after Step 7 passes, and only if the user agrees (ask once, after Step 7). It's a separate change from the UI migration, so give it its own commit if the user asked for commits.

1. In `src/app/<Category>/`, list the `github.com/project-flogo/*` modules that `go.mod` requires **directly** (lines without `// indirect`). Show available updates with `go list -m -u github.com/project-flogo/...`; it also lists indirect modules, which you don't update (tidy handles them).
2. If a `replace` directive points any of them elsewhere, leave that module alone and report it.
3. **Snapshot first.** Copy `go.mod`, `go.sum` and `vendor/` (if present) exactly as they are now, including any Step 7a changes, to a directory **outside the repo**, e.g. one made with `mktemp -d` (don't use a path relative to `src/app/<Category>`: that is inside the repo). Then record a baseline with `go vet ./... ; go build ./... ; go test ./...` on this state. Don't reuse the Step 0 baseline or the F0 backup: Step 7a may have changed these files since.
4. Update only those direct modules: `go get github.com/project-flogo/core@latest github.com/project-flogo/flow@latest ...` (only the ones listed in step 1), then `go mod tidy`. If `vendor/` exists, also run `go mod vendor`.
5. Review the change with `diff -u <snapshot>/go.mod go.mod` (or `git diff go.mod` if Step 7a was committed). Expected changes are the project-flogo lines (`go.sum` changes too, which is normal), indirect dependencies they pulled up, and possibly the `go` or `toolchain` line. Report every changed line outside project-flogo, and say if the `go` line went up (CI and contributors need that Go version).
6. Re-run `go vet ./... ; go build ./... ; go test ./...` and compare with the step 3 baseline. If anything **new** fails, **restore from the snapshot**: delete `vendor/` if the snapshot has none, then copy `go.mod`, `go.sum` and `vendor/` back, and confirm `go build ./...` matches the baseline again. Don't use `git checkout -- go.mod go.sum vendor`: in the default no-commit workflow that would also undo the Step 7a port. Report the failure and the versions that caused it. Don't change Go code to make an upgrade compile.
7. Delete the snapshot once the update is kept or rolled back, and say which in the report.

In folder mode, offer this only if the input has its own `go.mod`, and run it in that directory. The snapshot approach above needs no git.

## Step 8: Report

Summarize for the user:
- contributions migrated, and handlers deleted as empty or deprecated;
- files removed and files added;
- STOP-list items found and what was decided;
- descriptor changes, the version bump decision (and any CI properties file updated with it), and the `tag` decision: added, already present, or left to CI (then remind the user to add `tag` only to a hand-packaged copy for local testing);
- the legacy Go port (Step 7a): packages ported, tests migrated, anything left unported and why;
- the project-flogo update (Step 7b): old → new versions, other `go.mod` changes, or why it was skipped or reverted;
- verification results, including anything skipped (e.g. no registry token);
- every `.subscribe` that remains, with the reason it couldn't be rewritten;
- behaviour changes the rewrite forced: fire-and-forget calls now ordered, switch fall-through made explicit, `NEVER` kept for V2 hangs;
- anything flagged for manual follow-up (legacy CI workflows, native libraries, internal services, rewritten anti-patterns);
- next steps: `guide/building-custom-contributions-3x.md` in this skill's folder (§7–8) for packaging the result and loading it in the 3.x VS Code extension.

Don't commit or push unless the user asks.

---

## Folder mode (standalone activity / trigger / connector folders)

Use this when the contributor has only contribution folders, e.g. `myactivity/` containing `activity.json`, `activity.go`, `activity.ts`, `activity.module.ts` and `icons/`. The output is the **same folders migrated in place**. No project files are added to them unless the user asks for a scaffold (F6).

Accepted input shapes, all handled the same way:
- one or more contribution folders, each holding a descriptor;
- a **category folder** `<Category>/{activity,trigger,connector}/<name>/`, with or without its own `contribution.json`. A `contribution.json` outside `src/app` is kept unchanged and reused by F6;
- either of the above inside a **zip wrapper** (e.g. `MyContrib/MyContrib/activity/...`). Descend to the folder that holds `activity/`, `trigger/` or `connector/`, or to the descriptor folders themselves.

### F0: Collect, clean and decide
1. Find every descriptor (`activity.json`, `trigger.json`, `connector.json`) under the input and record its folder and type.
2. **Archive junk** (do the step 5 backup first, so the backup is an exact copy): delete `__MACOSX/`, `.DS_Store` and `Thumbs.db` anywhere in the input, and list them in the report. They are zip/OS artifacts, not contribution files.
3. **Is there any V2 UI?** Use the pre-check result. If no folder has V2 UI and there is no legacy Go, the pre-check has already stopped with "does not require any changes". If no folder has V2 UI but the Go code imports flogo-lib or flogo-contrib, ask about Step 7a first. If the user declines, change nothing except the F3 `contribution.json` rules, and report as the pre-check says. If they agree: back up as in step 5, run the F1 STOP scan, skip the category (step 4) and F2, apply F3, skip F4, run Step 7a, then report (F5) with the UI as "no migration needed". Folders that are already V3 are left out of F2–F4.
4. **Category:** take it from any descriptor's `display.category`, then the folder that holds a `contribution.json`, then a `src/app/<Category>/` or `/<Category>/{activity,trigger,connector}/` segment in a `ref` (not for legacy refs under `github.com/TIBCOSoftware/` or `github.com/project-flogo/`, where that segment is a repo name). Otherwise ask. A `getConnections("<X>")` in the TS names the **connection's** category, which may belong to another project.
5. **Back up before changing anything.** Copy the whole input root to a sibling **outside** it: `<input-root>.v2-backup/`, keeping relative paths. If that sibling would land inside an `activity/`, `trigger/` or `connector/` folder (the user named one contribution folder), climb to the first ancestor outside those folders and back up from there. Never put backups inside an `activity/`, `trigger/` or `connector/` folder; Vite's `**/*.ts` glob would pick up the V2 files later. Every diff review in F2 runs against this backup, because there may be no git history.

### F1: Inventory and STOP scan
Run **Step 1** on the folders: handler via `useClass`, helper `.ts` files, and the STOP table (its rows refer to TypeScript unless they name a Go or JSON file). Show the inventory to the user and wait for confirmation, unless they said to proceed without asking.
- Rows about `go.mod`, `.gitmodules` and `contribution.json` apply only if those files are present.
- A handler that imports a file **outside** its folder (e.g. `../shared/util`) is a STOP item: list it and ask the user for that file.
- Go imports of sibling contributions that weren't supplied (e.g. `.../connector/<name>`) aren't a STOP, since Go isn't changed, but list them in the report.
- **Legacy Flogo Go libraries:** if the Go code imports `github.com/TIBCOSoftware/flogo-lib` or `.../flogo-contrib` (pre-`project-flogo/core`), report it and offer Step 7a after the UI migration (or instead of it, if there is no TypeScript).
- A `getConnections("<X>")` category can't be checked in folder mode; keep it unchanged and note it.

### F2: Migrate the TypeScript in place
Apply **Steps 4–5** to each folder. Without git, the move in Step 4.1 is a plain rename: delete the NgModule `*.module.ts`, then rename the handler file to that module name (`mv activity.ts activity.module.ts`). The **never retype** rule applies unchanged.

Review each module against the backup with `diff -u -w <backup>/<path>/<handler>.ts <path>/<name>.module.ts` and `node <skill-dir>/scripts/check-literals.mjs <backup>/<path>/<handler>.ts <path>/<name>.module.ts`. Use the same rules as Step 7; splitting one import block into a contrib-sdk block and a core-sdk block counts as an imports hunk.

Also delete these legacy files if they sit inside a folder: `index.ts`, `*.spec.ts`, V2 deploy scripts, and compiled V2 `.js` / `.js.map` files next to a migrated or deleted `.ts` (see Step 2). Run the Step 7 forbidden-import and `.subscribe` greps against the input root, excluding the backup. The line-ending rules from Step 7 apply too: keep CRLF if the V2 files use it, and don't use `sed -i`.

### F3: Descriptor conventions
Apply **Step 6** to any `connector.json`:
- **Don't add** a `Save` action if the connector doesn't declare one. Other actions (e.g. `Connect`, `Test`) are kept as they are; flag any that make network calls.
- "Hide `name`" means merging `"visible": false` into the existing `display` object of the connector's own `name` setting. Do this only if the **connector's** TypeScript no longer reads its `name` field. Activities listing connection names in a dropdown don't count.

There is no version bump in folder mode. Don't change Go files or other descriptors.

**`contribution.json` and `tag`.** The migrated folders load in the designer without it, but the 3.x app build fails without a `contribution.json` that has `version` and `tag`. Handle it by input shape, always asking first:
- **Category folder, `contribution.json` has `version` and `tag`:** nothing to do.
- **Category folder, `contribution.json` without `tag`:** offer to add `"tag": "<version>"` after `version` (default yes), and change nothing else in the file. If `version` is missing too, ask for it.
- **Category folder, no `contribution.json`:** offer to create the minimal file from F6 step 3 (`name`, `version`, `tag`, `category`, in that order) in the category folder. Show it before writing.
- **Loose contribution folders, no category folder:** create nothing, since `contribution.json` belongs at the category root. Nothing to ask; report that one is needed, print a ready-to-paste minimal file with the inferred category, and point to F6 or guide §7 for where it goes.

Values for a new or printed file: suggest `name` = `<Category> Flogo Extension` and `version` = the highest `version` among the descriptors (there is no bump in folder mode; `1.0.0` if none have one), with `tag` = `version`. Ask the user to confirm or change them when creating the file. F6's `3.0.0` default applies only to a scaffolded project.

### F4: Verify in a throwaway project (doesn't touch the user's folders)
1. Create a **unique** temp directory with `VERIFY=$(mktemp -d)`; parallel runs must not share one. Copy in `templates/package.json` (`{{REPO_NAME}}` = `v3-verify`, the `license` line (the one holding `{{LICENSE}}`) removed, `lodash-es` removed unless imported), `templates/tsconfig.json`, `templates/.npmrc`, and `templates/vite.config.mjs` with `{{CATEGORY}}` filled in.
2. Copy each migrated folder (the `.ts` files are enough) to `$VERIFY/src/app/<Category>/<type>/<folder-name>/`, where `<type>` is `activity`, `trigger` or `connector`.
3. **Runtime libraries:** add every non-SDK package the handlers import (e.g. `aws-sdk`) to `dependencies`. With no V2 `package.json` to copy the version from, use the latest release of the **major version whose API the code uses** (e.g. `somelib@^2` for code written against its v2 API). Flag deprecated or end-of-life libraries in the report. Large libraries may be emitted as a shared chunk (`dist/*.mjs` next to the module files); report that the chunk must ship with the modules.
4. `cd "$VERIFY"`, then run `pnpm install`, then `pnpm typecheck`, then `pnpm compile`. They need `NPM_AUTH_TOKEN`; if it's missing, say so and stop F4 here.
5. Go: if the folders came with a `go.mod` higher up, run `go vet ./... ; go build ./...` there. Otherwise run `go vet`/`go build` only if the user can supply the module context. Otherwise report Go as not verified; it wasn't changed anyway.
6. Fix TS failures **in the user's folders**, not in the temp copy, then re-copy and re-run. Delete `$VERIFY` when done.

On Windows (Git Bash), pass paths to `node` in `C:/...` form (`cygpath -m <path>`), not as `/c/...` or `/tmp/...`.

### F5: Report
Report the same items as Step 8, without the version-bump item. Also include:
- the `contribution.json` / `tag` outcome from F3 (added, created, already present, or the ready-to-paste file for loose folders);
- the inferred category and how it was found;
- archive junk removed;
- Go imports of contributions that weren't supplied, and the Step 7a result for legacy `flogo-lib` code;
- runtime libraries added, with versions and deprecation notes;
- the backup location. The user can delete `<input-root>.v2-backup/` once they've reviewed the result.

Mention that a V3 project around these folders needs `templates/` (F6) or an existing V3 repo to build and package. Point the user to `guide/building-custom-contributions-3x.md` (§7–8) for packaging the result and loading it in the 3.x VS Code extension.

### F6: Optional scaffold (only if the user asks)
If the user wants a full V3 project around the folders:
1. Ask for the repo name, category, version (start at `3.0.0` if unknown), and Go module path. Use `github.com/<org>/<repo>/src/app/<Category>` if the user doesn't say.
2. Create `src/app/<Category>/{activity,trigger,connector}/<name>/` and move the migrated folders in.
3. If the input already had a `contribution.json`, move it to `src/app/<Category>/contribution.json` and add `"category"` if it's missing. Otherwise create a minimal one:
   ```json
   {
     "name": "<Display title, e.g. Flogo Connector for Foo>",
     "version": "<version>",
     "tag": "<version>",
     "category": "<Category>"
   }
   ```
   If the input's `contribution.json` has no `tag`, add it as in F3.
   `description` and `image` (path to an icon relative to the category folder) are optional. Show the file to the user to confirm.
4. Add every file from `templates/` at the root, as in Step 3, including the runtime libraries from F4.
5. If no `go.mod` exists, don't create one silently. Ask, because the descriptors' `ref` paths must match the Go module path. Then run Step 7.
