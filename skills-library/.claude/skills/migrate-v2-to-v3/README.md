# Migrate a Flogo Contribution from V2 to V3 — User Guide

> Move your own Flogo **activities, triggers and connectors** from the V2 UI stack (Angular 2 + wi-studio,
> Gulp/Babel/npm) to the V3 stack (`@tibcosoftware/flogo-contrib-sdk`, Vite, pnpm), with an AI coding
> assistant doing the repetitive rewriting and checking its own work.

## Who this is for

You have written a custom Flogo contribution (an activity, trigger or connector) for Flogo 2.x and want it to
run on Flogo 3.x. Your contribution has two parts:

| Part | What happens to it |
|---|---|
| **Go code** (the runtime logic) | **Left alone.** The V3 UI migration needs no Go changes. |
| **TypeScript UI code** (the design-time forms in Flogo Designer) | **Rewritten** to the V3 SDK and built with Vite + pnpm. |

No access to TIBCO-internal systems is needed. The V3 SDK packages are public.

## What the skill does

1. **Checks first whether you need to migrate at all.** If there is no V2 UI code and no legacy `flogo-lib` Go,
   it stops with "no changes required". If your project is already V3 but uses the old `@tibco/` package scope,
   it only renames the scope.
2. **Inventories your contribution** and flags anything it cannot port (platform-internal services). It does not
   guess at those: it tells you.
3. **Replaces the old tooling** (Gulp, Babel, npm scripts) with `package.json`, `tsconfig.json`,
   `vite.config.mjs`, `.npmrc` and a `Makefile` for the V3 build.
4. **Rewrites each handler** into the merged `*.module.ts` layout, with the V3 imports and the new API calls.
5. **Applies the V3 descriptor conventions** (JSON only).
6. **Verifies** with install, typecheck, compile, a check that your string and regex literals survived
   unchanged, and the Go build compared with a baseline taken before it started.
7. **Reports** what changed, what it could not verify, and what needs your attention.

Names that other things depend on are never renamed: field names, descriptor `ref`s, the connection
`category`, Go import paths and stored values. Existing apps keep working.

Two **optional** Go steps are offered, and run only if you say yes:
- port legacy `flogo-lib` Go code to `project-flogo/core`;
- update the `project-flogo` modules in `go.mod`.

## Before you start

| You need | Why |
|---|---|
| **Node.js** (LTS) and **pnpm** | Build the UI |
| **Go** | Check that the Go side still builds |
| **Git**, with a **clean working tree** | The skill refuses to start on uncommitted changes and works on a new branch (for example `v3/migrate`) |
| **A GitHub personal access token** with the `read:packages` scope | The V3 SDK packages are public, but GitHub Packages still requires a token to download them |
| An AI coding assistant that supports skills (such as Claude Code) | Runs the skill |

### Set up the package token

1. On GitHub, create a **personal access token (classic)** with the **`read:packages`** scope only.
2. Put it in an environment variable. **Do not** paste it into a file or into the chat:

   ```bash
   # macOS / Linux / Git Bash
   export NPM_AUTH_TOKEN=<your token>
   ```

   ```powershell
   # Windows PowerShell
   $env:NPM_AUTH_TOKEN = "<your token>"
   ```

3. The skill creates a project `.npmrc` that reads the token from `NPM_AUTH_TOKEN`. The token itself is never
   written to a file, so it cannot be committed by accident.

If you work at TIBCO, also authorize the token for SSO on the TIBCOSoftware organization (GitHub → Settings →
Developer settings → your token → **Configure SSO**). External developers do not need this step.

## How to invoke it

Open your assistant in the **root of your contribution repo**, on your V2 branch:

- **Slash command:** `/migrate-v2-to-v3`
- **Natural language:** *"Migrate this Flogo contribution to V3."*

It works in two modes and picks the right one itself:

| Mode | Use it when |
|---|---|
| **Repo mode** | You have the whole repo (`src/app/<Category>/contribution.json`). It migrates in place on a working branch. |
| **Folder mode** | You only have loose activity, trigger or connector folders (or a zip extract). It migrates them in place and proves the result in a throwaway project, without touching anything else of yours. |

### Example prompts

> *"Migrate this Flogo contribution to V3. Check first whether anything needs migrating."*
>
> *"Migrate the activity folders under `src/app/MyConnector` to V3 and verify the build."*
>
> *"This repo is already on V3 but uses the old `@tibco/flogo-*` scope; move it to `@tibcosoftware`."*
>
> *"Also port the legacy flogo-lib Go code to project-flogo/core."* (optional, asked for explicitly)

## What to expect

- It will **ask before** anything that is optional or changes a version.
- It will **stop and tell you** about anything it cannot port instead of guessing.
- At the end you get a report: files changed, the checks that passed, the checks that were skipped and why, and
  any follow-ups. For example, if your CI does not build the UI yet, it tells you so.
- It only commits if you ask, and then in reviewable pieces: tooling, then TypeScript, then descriptors,
  then the optional Go steps.

## Troubleshooting

| Symptom | Cause and fix |
|---|---|
| `401 Unauthorized` on `pnpm install` | `NPM_AUTH_TOKEN` is not set in this shell, or the token lacks `read:packages`. |
| `403 … SAML enforcement` | TIBCO-internal token: authorize it for SSO on the TIBCOSoftware organization. |
| "Working tree is not clean" | Commit or stash your changes, then run it again. |
| Install still resolves an old SDK version | A stale `pnpm-lock.yaml`; the skill deletes and regenerates it. Clear the pnpm metadata cache if you see an old "latest". |
| A service it says it cannot port | A platform-internal service has no public V3 equivalent. See the report; that part needs a manual change. |

## What is in the skill folder

| Path | Purpose |
|---|---|
| `SKILL.md` | The instructions the assistant follows |
| `guide/building-custom-contributions-3x.md` | A full guide to building V3 contributions, with the package-access notes |
| `references/` | V2 to V3 API mapping, before and after examples, and the optional Go port mapping |
| `templates/` | Config files copied into your project |
| `scripts/check-literals.mjs` | Checks that string and regex literals were not altered |

## Limitations

- It migrates the **UI and build tooling**. Go behaviour is not changed or tested beyond building it and comparing
  it with the baseline taken at the start.
- It cannot verify that your Flogo runtime provides the `@tibcosoftware/*` modules at load time. Test the built
  contribution in Flogo 3.x before you release it.
- Review the diff. The assistant is careful, but you own the result.
