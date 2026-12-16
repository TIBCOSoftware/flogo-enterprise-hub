# BeautyCo — TIBCO Flogo® 3 Retail Demo

> This is the **TIBCO Flogo® 3** version of the [BeautyCo retail demo](../../../Feature_Samples/demo_retail/).
> Each app is a folder-based Flogo 3 project (a folder containing `app.fgmd`) instead of a single `.flogo` file.

An enterprise-ready demo showcasing TIBCO Flogo® 3 as the integration backbone for an AI-powered retail platform. Built for live customer demonstrations.

> **Branding:** All assets use "BeautyCo" / "GlowRewards" as placeholders. Swap to the actual customer name in PostgreSQL seed data and app property values before the demo — no code changes required.

![Demo GIF](../../../Feature_Samples/demo_retail/beauty-intelligence-agent/retailco-demo.gif)

*(Recorded with the 2.x version of the demo.)*

---

## Demo — Beauty Intelligence Agent

**Folder:** [`beauty-intelligence-agent/`](beauty-intelligence-agent/)  
**Pattern:** Agentic AI — Claude calls Flogo MCP tools  
**Port:** MCP 8036 · Mock API 8091  
**Database:** `beauty_db`

### Concept

Flogo acts as the **MCP tool server** exposing the retailer's enterprise data as 12 AI-callable tools. Claude autonomously calls these tools to generate hyper-personalized beauty consultations, loyalty offers, and next-best-actions. The enterprise data stays on-prem behind the firewall.

### Demo Story

> *"A Diamond member walks into store 0847. Claude calls the Flogo tools, pulls her purchase history, identifies her skin concerns, checks live inventory, creates a targeted loyalty offer, queues a replenishment email, and writes the consultation back to your database — all without a single line of custom code."*

### The 12 MCP Tools

| Tool | Connector | Returns |
|---|---|---|
| `GetMemberProfile` | PostgreSQL | Name, tier, preferred store, KYC |
| `GetPurchaseHistory` | PostgreSQL | Last 20 transactions by SKU/brand/category |
| `GetLoyaltyAccount` | PostgreSQL | Points balance, tier progress, next expiry |
| `GetBeautyProfile` | PostgreSQL | Skin tone/concerns, hair texture, allergy flags |
| `GetActiveCampaigns` | REST mock | Active promos eligible for this member |
| `GetProductInventory` | REST mock | Stock level + GWP promos per SKU/store |
| `GetStoreContext` | REST mock | Store hours, events, advisor availability |
| `GetRecentReturns` | PostgreSQL | Last 6 months of returns with reasons |
| `UpsertConsultationRecord` | PostgreSQL | Write consultation + recommended SKUs |
| `CreateLoyaltyOffer` | PostgreSQL | Generate targeted offer (BONUS_POINTS/BIRTHDAY/etc.) |
| `TriggerMarketingSequence` | REST mock | Queue post-visit email/push sequence |
| `LogAgentDecision` | PostgreSQL | Audit log with reasoning + confidence score |

### Demo Members (seed data)

| Member ID | Name | Tier | Demo Hook |
|---|---|---|---|
| `M-7724-ASHA` | Asha Patel | DIAMOND | Heavy skincare buyer, 4,200 points |
| `M-1138-CASS` | Cassandra Williams | PLATINUM | Birthday month = today → triggers birthday offer WOW |
| `M-0042-JUNE` | June Chen | MEMBER | New member, paraben allergy flagged — safety check fires |

### Prerequisites

- **TIBCO Flogo® 3.0.0 or later** with the TIBCO Flogo® 3 VS Code extension.
- **PostgreSQL 14+** and `psql`.
- **PostgreSQL ODBC driver** (Flogo connector prerequisite) — install it before you open the apps in the designer: VS Code Command Palette → **Install Prerequisites for Flogo Connectors…** → PostgreSQL, then reload VS Code ([details](../../../../../skills-library/.claude/skills/agentic-ai-use-case-builder/references/connector-prereqs.md)).
- **Claude Desktop** (or another MCP client). Full list: [beauty-intelligence-agent/README.md](beauty-intelligence-agent/README.md#prerequisites).

### Quick Start

1. Create the database (the base schema already includes both patches):
   ```bash
   psql -U postgres -c "CREATE DATABASE beauty_db;"
   psql -U postgres -d beauty_db -f beauty-intelligence-agent/database/beauty-schema.sql
   ```
2. Open `beauty-intelligence-agent/` in VS Code with the TIBCO Flogo® 3 extension and set
   `PostgreSQL.beauty-pg-conn-001.Password` in `beauty-intelligence-agent/beauty-intelligence-agent/app.fgprops`.
3. In **FLOGO3: WORKSPACE APPS EXPLORER**, right-click `beauty-mock-apis` → **Run As Executable** (port 8091), then
   `beauty-intelligence-agent` → **Run As Executable** (port 8036). Add a Local Runtime in **RUNTIME EXPLORER** first
   if you don't have one.
4. Connect Claude Desktop — add to `claude_desktop_config.json`:
   `{ "mcpServers": { "beauty-agent": { "url": "http://localhost:8036/mcp" } } }`

---

**[→ Full README with all details](beauty-intelligence-agent/README.md)**
