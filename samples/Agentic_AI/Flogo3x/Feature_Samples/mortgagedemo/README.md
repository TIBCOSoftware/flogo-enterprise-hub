# Mortgage AI Processor — Flogo MCP Server Demo (TIBCO Flogo® 3)

> This is the **TIBCO Flogo® 3** version of the [Mortgage AI Processor](../../../Feature_Samples/mortgagedemo/) sample.
> Each app is a folder-based Flogo 3 project (a folder containing `app.fgmd`) instead of a single `.flogo` file.
> The database script and demo scripts are the same.

An autonomous mortgage assessment system built on **TIBCO Flogo® 3**. Exposes 10 enterprise tools via the **Model Context Protocol (MCP)**, enabling Claude Desktop (or any MCP-compatible AI agent) to conduct a complete loan assessment — pulling credit scores, verifying employment, calculating DTI, and issuing a binding decision — without the mortgage officer touching a single internal system.

![Demo GIF](../../../Feature_Samples/mortgagedemo/mortgage-mcp-demo.gif)

*(Recorded with the 2.x version of the sample; the 3.x apps expose the same tools on the same ports.)*

---

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│  Mortgage Officer (or automated agent)                          │
│  "Assess application APP-001 for Sarah Mitchell"                │
└───────────────────────┬─────────────────────────────────────────┘
                        │  Natural language prompt
                        ▼
┌─────────────────────────────────────────────────────────────────┐
│  Claude Desktop (or any MCP client)                             │
│  Autonomous tool selection + sequencing                         │
└───────────────────────┬─────────────────────────────────────────┘
                        │  MCP over streamable HTTP · port 8035
                        ▼
┌─────────────────────────────────────────────────────────────────┐
│  TIBCO Flogo® 3  —  mortgage-mcp-server                         │
│                                                                 │
│  READ TOOLS (investigation phase):                              │
│  ├── GetApplicantProfile   → PostgreSQL  mortgage_db            │
│  ├── GetCreditScore        → REST        credit bureau API      │
│  ├── GetPropertyValuation  → REST        property valuation     │
│  ├── CheckExistingDebts    → PostgreSQL  existing_debts table   │
│  ├── VerifyEmployment      → REST        employment API         │
│  └── CalculateDTI          → REST        DTI calculation API    │
│                                                                 │
│  WRITE TOOLS (decision phase):                                  │
│  ├── ApproveMortgage       → PostgreSQL  mortgage_decisions     │
│  ├── EscalateToUnderwriter → PostgreSQL  + EMS queue            │
│  ├── DeclineMortgage       → PostgreSQL  mortgage_decisions     │
│  └── LogDecision           → PostgreSQL  audit_log              │
└───────────────────────┬─────────────────────────────────────────┘
                        │
              ┌─────────┴──────────┐
              ▼                    ▼
┌─────────────────────┐  ┌─────────────────────────────┐
│  PostgreSQL         │  │  mortgage-mock-apis (Flogo)  │
│  mortgage_db        │  │  port 9091                   │
│  ├─ applicants      │  │  ├─ GET  /credit             │
│  ├─ existing_debts  │  │  ├─ POST /valuation          │
│  ├─ mortgage_       │  │  ├─ GET  /employment         │
│  │   decisions      │  │  └─ GET  /calculate-dti      │
│  └─ audit_log       │  └─────────────────────────────┘
└─────────────────────┘
```

---

## Apps in This Sample

| Project Folder | Description |
|---|---|
| `mortgage-mcp-server` | **MCP Server** — port `8035`, endpoint `/mcp`. The 10 mortgage tools, backed by PostgreSQL, the mock REST APIs and (optionally) TIBCO EMS. |
| `mortgage-mock-apis` | **Mock REST backend** — port `9091`. Credit bureau, property valuation, employment verification and DTI calculation endpoints returning demo data. |

Each project folder contains an `app.fgmd` and is detected automatically by the TIBCO Flogo® 3 VS Code extension.

Other files: `database/mortgage-schema.sql` (PostgreSQL DDL + seed data), `scripts/demo-mortgage-mcp.ps1` (interactive PowerShell presenter) and `scripts/record_demo.py` (MCP cast recorder, stdlib only).

---

## The 10 MCP Tools

### Read Tools — Investigation Phase

| Tool | Connector | What Claude Gets |
|---|---|---|
| `GetApplicantProfile` | PostgreSQL `applicants` table | Full name, DOB, address, KYC status, risk band |
| `GetCreditScore` | REST → credit bureau API | Score (300–850), defaults count, payment history %, utilization % |
| `GetPropertyValuation` | REST → property valuation API | Estimated value, LTV ratio, confidence score |
| `CheckExistingDebts` | PostgreSQL `existing_debts` table | All active debts, lender names, monthly obligations |
| `VerifyEmployment` | REST → employment verification API | Employment status, annual income, tenure (months) |
| `CalculateDTI` | REST → DTI calculation API | DTI ratio, affordability flag |

### Write Tools — Decision Phase

| Tool | Connector | What It Does |
|---|---|---|
| `ApproveMortgage` | PostgreSQL `mortgage_decisions` | Records approval: loan amount, interest rate, LTV, DTI |
| `EscalateToUnderwriter` | PostgreSQL + EMS | Writes escalation record + publishes to `UNDERWRITING.QUEUE` |
| `DeclineMortgage` | PostgreSQL `mortgage_decisions` | Records decline with reason code and AI reasoning |
| `LogDecision` | PostgreSQL `audit_log` | Regulatory audit record: tools used, AI reasoning, confidence |

**Note:** Claude autonomously selects which read tools to call and in what order. The write tools are mutually exclusive — exactly one of Approve, Escalate, or Decline is called per assessment. `LogDecision` is always called last.

---

## Demo Scenario

The database seeds one applicant, and the mock APIs return a matching, approvable profile:

| Applicant ID | Applicant | Key signals (from the mock APIs) | Expected outcome |
|---|---|---|---|
| `APP-001` | Sarah Mitchell | Credit 742, annual income 125,000, property value 485,000, DTI 29.8% | **APPROVED** |

To demo the escalate or decline paths, change the values the `mortgage-mock-apis` flows return (for example a lower credit score or a higher DTI) and ask again.

---

## Prerequisites

| Tool | Version | Purpose |
|---|---|---|
| TIBCO Flogo® 3 VS Code extension | 3.0.0+ | Design and run the Flogo 3 apps |
| PostgreSQL server + `psql` | ≥ 14 | The `mortgage_db` database |
| PostgreSQL ODBC driver | — | Flogo connector prerequisite — install before opening the apps in the designer: VS Code Command Palette → **Install Prerequisites for Flogo Connectors…** → PostgreSQL, then reload VS Code ([details](../../../../../skills-library/.claude/skills/agentic-ai-use-case-builder/references/connector-prereqs.md)) |
| TIBCO EMS client | 10.3.0+ | Optional — only for the EMS escalation in `EscalateToUnderwriter` (it falls back to PostgreSQL-only); Flogo connector prerequisite, x86_64 only ([details](../../../../../skills-library/.claude/skills/agentic-ai-use-case-builder/references/connector-prereqs.md)) |
| Claude Desktop (or another MCP client) | Latest | MCP client — connects to port 8035 |
| Python | ≥ 3.9 | `record_demo.py` — no pip packages required (optional) |

---

## Setup & Run

### 1. Create and seed the database

From this folder:

```bash
psql -h localhost -U postgres -c "CREATE DATABASE mortgage_db;"
psql -h localhost -U postgres -d mortgage_db -f database/mortgage-schema.sql
```

Verify:
```bash
psql -h localhost -U postgres -d mortgage_db -c "SELECT id, first_name, last_name FROM applicants;"
```

Expected output: one row (`APP-001`, Sarah Mitchell).

### 2. Open the apps and set the App Properties

Open this folder in VS Code with the TIBCO Flogo® 3 extension. It detects both projects (`mortgage-mcp-server`, `mortgage-mock-apis`). Open `mortgage-mcp-server/app.fgprops` and set at least `PostgreSQL.MortgageDBConnection.Password` — it ships as the encrypted placeholder `SET_YOUR_DB_PASSWORD`, shown as a password field in the designer. See [App Properties Reference](#app-properties-reference) for the rest.

### 3. Start the mock APIs

1. Click the **Flogo 3** icon in the VS Code activity bar → in **RUNTIME EXPLORER**, add a Local Runtime with the **+** button and **Save**.
2. In **FLOGO3: WORKSPACE APPS EXPLORER**, right-click `mortgage-mock-apis` → **Run As Executable**. The native binary is produced in the app's `bin/` folder and logs stream to the integrated terminal.

Verify:
```bash
curl "http://localhost:9091/credit?applicantId=APP-001"
# {...,"creditScore":742,...}
```

### 4. Start the MCP server

Right-click `mortgage-mcp-server` → **Run As Executable**. The MCP server listens on `http://localhost:8035/mcp`.

Verify:
```bash
curl -s -X POST http://localhost:8035/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

You should see the 10 tools.

### 5. Connect Claude Desktop

Add this entry to your Claude Desktop MCP configuration (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "mortgage-processor": {
      "url": "http://localhost:8035/mcp"
    }
  }
}
```

Restart Claude Desktop. The 10 mortgage tools should appear in the tools list.

### 6. Run a demo assessment

In Claude Desktop, type:

> *"Please assess the mortgage application for applicant APP-001 (Sarah Mitchell) and provide a recommendation."*

Claude will autonomously call the Flogo tools, analyze the results, and return a structured decision. Check what was written:

```bash
psql -h localhost -U postgres -d mortgage_db -c "SELECT * FROM mortgage_decisions;"
psql -h localhost -U postgres -d mortgage_db -c "SELECT * FROM audit_log;"
```

---

## App Properties Reference

All configuration lives in `mortgage-mcp-server/app.fgprops` — no hardcoded values.

| Property | Default | Description |
|---|---|---|
| `MCPServer.Port` | `8035` | MCP server port |
| `API.CreditBureau.URL` | `http://localhost:9091/credit` | Credit bureau endpoint |
| `API.PropertyValuation.URL` | `http://localhost:9091/valuation` | Property valuation endpoint |
| `API.Employment.URL` | `http://localhost:9091/employment` | Employment verification endpoint |
| `API.CalculateDTI.URL` | `http://localhost:9091/calculate-dti` | DTI calculation endpoint |
| `PostgreSQL.MortgageDBConnection.Host` | `localhost` | PostgreSQL host |
| `PostgreSQL.MortgageDBConnection.Port` | `5432` | PostgreSQL port |
| `PostgreSQL.MortgageDBConnection.Database_Name` | `mortgage_db` | Database name |
| `PostgreSQL.MortgageDBConnection.User` | `postgres` | DB user |
| `PostgreSQL.MortgageDBConnection.Password` | `SET_YOUR_DB_PASSWORD` (encrypted) | **Set your password** |
| `PostgreSQL.MortgageDBConnection.Maximum_Open_Connections` | `10` | Connection pool size |
| `PostgreSQL.MortgageDBConnection.Maximum_Connection_Lifetime` | `0s` | Must be string `"0s"` |
| `EMS.MortgageEMSConnection.Server_URL` | `tcp://localhost:7222` | EMS server (optional) |
| `EMS.MortgageEMSConnection.User_Name` / `Password` | `admin` / empty (encrypted) | EMS credentials (optional) |

The EMS connection's authentication mode is **None** (Flogo 3 allows `None` or `SSL`; the user name and password are always sent).

The mock APIs have one property: `MockAPI.Port` (`9091`) in `mortgage-mock-apis/app.fgprops`.

---

## Recording the Demo

### Animated GIF (terminal demo)

```bash
# Start PostgreSQL, mortgage-mock-apis and mortgage-mcp-server first
python scripts/record_demo.py
# → writes mortgage-demo.cast

agg mortgage-demo.cast mortgage-mcp-demo.gif --font-size 14 --theme dracula
```

### Screen recording (MP4)

```powershell
.\scripts\demo-mortgage-mcp.ps1   # interactive step-by-step presenter
```

---

## Database Schema Summary

```sql
-- Core tables seeded by mortgage-schema.sql
applicants          -- personal details, KYC status, risk band
existing_debts      -- all active debts per applicant
mortgage_decisions  -- written by Approve / Escalate / Decline tools
audit_log           -- written by LogDecision (regulatory compliance)
```

The schema file includes realistic seed data for the demo applicant. No real PII is used.

---

## How the MCP Protocol Works

```
Claude Desktop
   POST /mcp  {"jsonrpc":"2.0","method":"initialize",...}
   POST /mcp  {"method":"notifications/initialized"}
   POST /mcp  {"method":"tools/list"}           ← gets 10 tools
   POST /mcp  {"method":"tools/call","params":{"name":"GetApplicantProfile",...}}
   POST /mcp  {"method":"tools/call","params":{"name":"GetCreditScore",...}}
   ...        (Claude chooses tool order autonomously)
   POST /mcp  {"method":"tools/call","params":{"name":"ApproveMortgage",...}}
   POST /mcp  {"method":"tools/call","params":{"name":"LogDecision",...}}
```

Each `tools/call` request is handled by a dedicated Flogo flow (`mortgage-mcp-server/flows/*.fgflow`). The flow reads from its PostgreSQL table or calls the mock REST API, then returns a JSON result to Claude via the MCP response. Claude's next tool call may depend on the previous result — autonomous chaining with no hardcoded sequence.

---

## Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| `tools/call` returns null | Tool arguments not mapped to the flow | Check the MCP trigger handler's argument mapping in the designer |
| PostgreSQL connection refused / auth failed | PostgreSQL not running, or the password is still the placeholder | Start PostgreSQL; set `PostgreSQL.MortgageDBConnection.Password` |
| Port 8035 already in use | Previous instance running | Stop the previous process |
| Read tools that call REST fail | `mortgage-mock-apis` not running | Start it first (step 3) |
| `Maximum_Connection_Lifetime` error | Value is integer, not string | Set to `"0s"` (string) in `app.fgprops` |
| EMS escalation fails | EMS not configured | `EscalateToUnderwriter` falls back to PostgreSQL-only write |
