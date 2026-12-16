# Beauty Intelligence Agent — Flogo MCP Server Demo (TIBCO Flogo® 3)

> This is the **TIBCO Flogo® 3** version of the [Beauty Intelligence Agent](../../../../Feature_Samples/demo_retail/beauty-intelligence-agent/) sample.
> Each app is a folder-based Flogo 3 project (a folder containing `app.fgmd`) instead of a single `.flogo` file.
> The database scripts, dashboard and demo scripts are the same.

A hyper-personalization engine for retail built on **TIBCO Flogo® 3**. Exposes 12 enterprise tools via the **Model Context Protocol (MCP)**, enabling Claude Desktop (or any MCP client) to conduct a complete in-store beauty consultation — reading loyalty history, checking inventory, creating targeted offers, and writing back to the database — from a single natural-language prompt.

> **Branding:** All assets use "BeautyCo" / "GlowRewards" as demo placeholders. Swap member names and store IDs in the PostgreSQL seed data only — no code changes required.

![Demo GIF](../../../../Feature_Samples/demo_retail/beauty-intelligence-agent/retailco-demo.gif)

*(Recorded with the 2.x version of the sample.)*

---

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│  Store Advisor (or automated agent)                             │
│  "Help Asha Patel (M-7724-ASHA) — she's in store 0847"          │
└───────────────────────┬─────────────────────────────────────────┘
                        │  Natural language prompt
                        ▼
┌─────────────────────────────────────────────────────────────────┐
│  Claude Desktop (or any MCP client)                             │
│  Autonomous tool selection — reads profile, history,            │
│  inventory, then writes consultation, offer, and audit          │
└───────────────────────┬─────────────────────────────────────────┘
                        │  MCP over streamable HTTP · port 8036
                        ▼
┌─────────────────────────────────────────────────────────────────┐
│  TIBCO Flogo® 3  —  beauty-intelligence-agent                   │
│                                                                 │
│  READ TOOLS (personalisation phase):                            │
│  ├── GetMemberProfile        → PostgreSQL  members table        │
│  ├── GetPurchaseHistory      → PostgreSQL  transactions table   │
│  ├── GetLoyaltyAccount       → PostgreSQL  loyalty_accounts     │
│  ├── GetBeautyProfile        → PostgreSQL  beauty_profiles      │
│  ├── GetActiveCampaigns      → REST mock   campaigns API        │
│  ├── GetProductInventory     → REST mock   inventory API        │
│  ├── GetStoreContext         → REST mock   store context API    │
│  └── GetRecentReturns        → PostgreSQL  returns table        │
│                                                                 │
│  WRITE TOOLS (action phase):                                    │
│  ├── UpsertConsultationRecord → PostgreSQL consultations table  │
│  ├── CreateLoyaltyOffer       → PostgreSQL loyalty_offers       │
│  ├── TriggerMarketingSequence → REST mock  marketing API        │
│  └── LogAgentDecision         → PostgreSQL audit_log            │
└───────────────────────┬─────────────────────────────────────────┘
                        │
              ┌─────────┴──────────┐
              ▼                    ▼
┌─────────────────────┐  ┌────────────────────────────────────┐
│  PostgreSQL         │  │  beauty-mock-apis (Flogo)          │
│  beauty_db          │  │  port 8091                         │
│  ├─ members         │  │  ├─ GET  /campaigns                │
│  ├─ transactions    │  │  ├─ GET  /inventory/{sku}          │
│  ├─ loyalty_accts   │  │  ├─ GET  /store/{storeId}          │
│  ├─ beauty_profiles │  │  ├─ POST /marketing/sequence       │
│  ├─ returns         │  │  └─ GET  /health                   │
│  ├─ consultations   │  └────────────────────────────────────┘
│  ├─ loyalty_offers  │
│  └─ audit_log       │  ┌────────────────────────────────────┐
└─────────────────────┘  │  Dashboard (port 8092)             │
                         │  dashboard/index.html              │
                         │  Live audit log viewer             │
                         └────────────────────────────────────┘
```

---

## Apps in This Sample

| Project Folder | Description |
|---|---|
| `beauty-intelligence-agent` | **MCP Server** — port `8036`, endpoint `/mcp`. The 12 tools, backed by PostgreSQL `beauty_db` and the mock REST APIs. |
| `beauty-mock-apis` | **Mock REST backend** — port `8091`. Campaigns, inventory, store context and marketing endpoints returning demo data. |

Each project folder contains an `app.fgmd` and is detected automatically by the TIBCO Flogo® 3 VS Code extension.

Other files:

```
beauty-intelligence-agent/
├── database/
│   ├── beauty-schema.sql             PostgreSQL DDL + seed data (already includes patch 001 and 002)
│   ├── beauty-schema-patch-001.sql   Upgrade patch for databases created from an older schema
│   └── beauty-schema-patch-002.sql   Upgrade patch for databases created from an older schema
├── dashboard/
│   ├── index.html                    Live audit log viewer
│   ├── dashboard_server.py           Python server (UI + JSON API from beauty_db)
│   └── requirements.txt              Python dependencies (psycopg2-binary)
└── scripts/
    ├── demo-live.ps1                 Interactive PowerShell presenter
    ├── demo-trigger.ps1              Demo trigger script
    └── record_demo.py                Python MCP cast recorder
```

---

## The 12 MCP Tools

### Read Tools — Personalisation Phase

| # | Tool | Connector | What Claude Gets |
|---|---|---|---|
| 1 | `GetMemberProfile` | PostgreSQL | Name, tier (Member/Platinum/Diamond), join date, preferred store, birth month, KYC |
| 2 | `GetPurchaseHistory` | PostgreSQL | Last 20 transactions: SKU, brand, category, price, channel, date |
| 3 | `GetLoyaltyAccount` | PostgreSQL | Points balance, tier progress, next expiry, redemption history |
| 4 | `GetBeautyProfile` | PostgreSQL | Skin tone, skin concerns, hair texture, allergy flags — safety-critical |
| 5 | `GetActiveCampaigns` | REST mock | Active promos for this tier: campaign_id, offer_type, discount, eligible_brands |
| 6 | `GetProductInventory` | REST mock | In-stock quantity, online availability, low-stock flag, GWP promos |
| 7 | `GetStoreContext` | REST mock | Store hours, upcoming events, advisor availability, store-level promotions |
| 8 | `GetRecentReturns` | PostgreSQL | Last 6 months of returns: SKU, brand, reason, resolution |

**Safety note:** `GetBeautyProfile` must be called before any product recommendation. Allergy flags are hard constraints — Claude is instructed to never recommend a flagged ingredient.

### Write Tools — Action Phase

| # | Tool | Connector | What It Does |
|---|---|---|---|
| 9 | `UpsertConsultationRecord` | PostgreSQL | Writes consultation: recommended SKUs, offer applied, channel, advisor notes |
| 10 | `CreateLoyaltyOffer` | PostgreSQL | Generates targeted offer: BONUS_POINTS / BIRTHDAY / TIER_CHALLENGE / PRODUCT_DISCOUNT |
| 11 | `TriggerMarketingSequence` | REST mock | Queues post-visit email or push: RESTOCK_REMINDER / NEW_LAUNCH / REPLENISHMENT |
| 12 | `LogAgentDecision` | PostgreSQL | Compliance audit: full reasoning text, tools used, outcome, confidence score |

---

## Demo Scenarios

Three pre-seeded members illustrate different use cases:

| Member ID | Name | Tier | Demo Hook | Wow Moment |
|---|---|---|---|---|
| `M-7724-ASHA` | Asha Patel | Diamond | 4,200 points, skincare loyalist | Claude identifies she's near a Platinum renewal and creates a tier-challenge bonus offer unprompted |
| `M-1138-CASS` | Cassandra Williams | Platinum | Birthday month = this month | Claude detects birth month from `GetMemberProfile` and triggers a birthday loyalty offer automatically |
| `M-0042-JUNE` | June Chen | Member | Paraben allergy flagged | Claude reads `GetBeautyProfile`, sees the paraben flag, and explicitly excludes all paraben-containing SKUs from recommendations |

---

## Prerequisites

| Tool | Version | Purpose |
|---|---|---|
| TIBCO Flogo® 3 VS Code extension | 3.0.0+ | Design and run the Flogo 3 apps |
| PostgreSQL server + `psql` | ≥ 14 | The `beauty_db` database |
| PostgreSQL ODBC driver | — | Flogo connector prerequisite — install before opening the apps in the designer: VS Code Command Palette → **Install Prerequisites for Flogo Connectors…** → PostgreSQL, then reload VS Code ([details](../../../../../../skills-library/.claude/skills/agentic-ai-use-case-builder/references/connector-prereqs.md)) |
| Claude Desktop (or another MCP client) | Latest | MCP client — connects to port 8036 |
| Python | ≥ 3.9 | Dashboard server (optional) |

---

## Setup & Run

### 1. Create and seed the database

From this folder:

```bash
psql -h localhost -U postgres -c "CREATE DATABASE beauty_db;"
psql -h localhost -U postgres -d beauty_db -f database/beauty-schema.sql
```

`beauty-schema.sql` already contains the changes from both patches. Apply `beauty-schema-patch-001.sql` and then
`beauty-schema-patch-002.sql` **only** to upgrade a `beauty_db` created from an older schema — on a fresh database
patch 001 fails because its changes are already there.

Verify:
```bash
psql -h localhost -U postgres -d beauty_db \
  -c "SELECT member_id, full_name, loyalty_tier FROM members;"
```

Expected: Three rows — Asha Patel (DIAMOND), Cassandra Williams (PLATINUM), June Chen (MEMBER).

### 2. Open the apps and set the App Properties

Open this folder in VS Code with the TIBCO Flogo® 3 extension. It detects both projects (`beauty-intelligence-agent`,
`beauty-mock-apis`). Open `beauty-intelligence-agent/app.fgprops` and set at least
`PostgreSQL.beauty-pg-conn-001.Password` — it ships as the encrypted placeholder `SET_YOUR_DB_PASSWORD`, shown as a
password field in the designer. See [App Properties Reference](#app-properties-reference) for the rest.

### 3. Start the mock APIs

1. Click the **Flogo 3** icon in the VS Code activity bar → in **RUNTIME EXPLORER**, add a Local Runtime with the
   **+** button and **Save**.
2. In **FLOGO3: WORKSPACE APPS EXPLORER**, right-click `beauty-mock-apis` → **Run As Executable**. The native binary
   is produced in the app's `bin/` folder and logs stream to the integrated terminal.

Verify:
```bash
curl http://localhost:8091/health
```

### 4. Start the MCP server

Right-click `beauty-intelligence-agent` → **Run As Executable**. The MCP server listens on `http://localhost:8036/mcp`.

Verify:
```bash
curl -s -X POST http://localhost:8036/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

You should see the 12 tools.

### 5. Connect Claude Desktop

Add to your Claude Desktop MCP configuration (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "beauty-agent": {
      "url": "http://localhost:8036/mcp"
    }
  }
}
```

Restart Claude Desktop. You should see 12 tools available.

### 6. Start the dashboard (optional)

```bash
cd dashboard
pip install -r requirements.txt
DB_PASSWORD=<your PostgreSQL password> python dashboard_server.py
# Open http://localhost:8092/
```

The dashboard reads `beauty_db` (env vars `DB_HOST`, `DB_PORT`, `DB_NAME`, `DB_USER`, `DB_PASSWORD`, `DASHBOARD_PORT`)
and shows the `LogAgentDecision` entries — every tool call Claude makes, the confidence score, and the final
recommendation. Compelling to show on a second screen during live demos.

### 7. Run the demo

In Claude Desktop, try any of these prompts:

**Scenario 1 — VIP Diamond member:**
> *"A Diamond member has just walked into store 0847. Member ID is M-7724-ASHA. Please generate a personalized consultation."*

**Scenario 2 — Birthday WOW:**
> *"I have member M-1138-CASS in front of me at the counter. Can you check her profile and see if there's anything special we should do for her today?"*

**Scenario 3 — Allergy safety check:**
> *"New member M-0042-JUNE is interested in our skincare range. Please do a full profile check before making any recommendations."*

---

## App Properties Reference

`beauty-intelligence-agent/app.fgprops`:

| Property | Default | Description |
|---|---|---|
| `MCP.Port` | `8036` | MCP server port |
| `MockAPI.BaseURL` | `http://localhost:8091` | Mock API server base URL |
| `PostgreSQL.beauty-pg-conn-001.Host` | `localhost` | PostgreSQL host |
| `PostgreSQL.beauty-pg-conn-001.Port` | `5432` | PostgreSQL port |
| `PostgreSQL.beauty-pg-conn-001.Database_Name` | `beauty_db` | Database name |
| `PostgreSQL.beauty-pg-conn-001.User` | `postgres` | DB user |
| `PostgreSQL.beauty-pg-conn-001.Password` | `SET_YOUR_DB_PASSWORD` (encrypted) | **Set your password** |

`beauty-mock-apis` has no app properties; its REST trigger listens on port `8091`.

---

## The Business Value Proposition

| Metric | Value |
|---|---|
| Enterprise tools called | **Up to 12** per consultation |
| Lines of custom integration code | **0** |
| Data leaves the network | **No** — all queries on-prem (only the MCP client's LLM sees tool results) |
| Audit trail | **100%** — every tool call logged |
| Hallucination risk | **Minimal** — Claude reads real DB data, not model memory |

**The close:** *"Every retailer has the data. Flogo makes that data AI-callable in hours, not months — with zero custom code and a full audit trail."*

---

## Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| `tools/call` returns null | Tool arguments not mapped to the flow | Check the MCP trigger handler's argument mapping in the designer |
| PostgreSQL connection refused / auth failed | PostgreSQL not running, or the password is still the placeholder | Start PostgreSQL; set `PostgreSQL.beauty-pg-conn-001.Password` |
| Allergy flag not respected | `GetBeautyProfile` not called | Ensure Claude's system prompt instructs it to call profile first |
| Port 8036 already in use | Previous instance running | Stop the previous process |
| Campaign / inventory / store tools fail | `beauty-mock-apis` not running | Start it first (step 3) |
| Dashboard shows no events | `dashboard_server.py` not running, or wrong `DB_PASSWORD` | Run `python dashboard_server.py` in `dashboard/` with your DB env vars |
| Schema patch error on a fresh database | The base schema already includes both patches | Skip the patches; apply them only to upgrade an older `beauty_db` |
