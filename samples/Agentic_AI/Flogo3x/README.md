# TIBCO Flogo® 3 Agentic AI Connector Samples

This directory contains **real-world sample applications** demonstrating the full capabilities of the **TIBCO Flogo® 3 Agentic AI Connector** — the enterprise-grade way to build, orchestrate, and govern AI agents inside Flogo integration flows.

> These are the **Flogo 3** versions of the Agentic AI samples. Each sample is a folder-based Flogo 3 project (a folder containing `app.fgmd`, `app.fgprops`, `flows/`, `triggers/`, and `connections/`) rather than a single `.flogo` file.

---

## What Is the Agentic AI Connector?

The Agentic AI Connector provides three primary building blocks:

| Component | Best For | Key Capabilities |
|---|---|---|
| **LLM Client Activity** | Lightweight, stateless, one-shot LLM inference in a flow | Dynamic LLM config (provider, model, apiKey as inputs — no pre-configured connection), MCP tools, A2A remote agents, text or JSON response |
| **AI Agent Activity** | Embedding LLM intelligence inside an existing Flogo flow | LLM provider connection, model selection, default PII guardrails, token limits, MCP tools, in-memory conversation history, agent handoff |
| **AI Agent Trigger** | Building full-featured autonomous agents with custom logic | All AI Agent Activity features **plus** custom tools (Flogo flows), custom guardrails (prompt injection / advanced PII), custom conversation stores (DB, file, Redis), agent hand-off orchestration |

An **Invoke AI Agent Trigger Activity** (`callagent`) bridges the two worlds: it lets any Flogo trigger (REST, WebSocket, Kafka, Timer, ...) deterministically dispatch a user prompt to an Agent Trigger and receive its response.


### Handler Types (Agent Trigger only)

| Handler Type | Purpose |
|---|---|
| **Tool** | A Flogo flow the LLM can call as a tool. Receives `toolParams` and returns `response`. |
| **Custom Guardrail** | A Flogo flow invoked on every LLM input **and** output. Use it for advanced PII redaction, prompt-injection prevention, jailbreak detection, or content policy enforcement. |
| **Custom Conversation Store** | Two Flogo flows — one for **STORE** (persist a new message) and one for **FETCH** (retrieve all messages). Together they give the agent durable, restartable conversation memory backed by any store (database, file system, Redis, S3, …). |

---

## Samples in This Directory

### 1. [Healthcare Patient Support Agent with HIPAA Guardrails](./Feature_Samples/Healthcare-Compliance-Agent/)
**Agent Trigger + Custom Guardrail + Custom Conversation Store + Custom Tools**

A HIPAA-aware patient support assistant built with OpenAI GPT-5.4. Features a custom PHI guardrail that redacts SSN, Date-of-Birth, and Medical Record Numbers (MRN) from every LLM input and output — and a file-based custom conversation store that provides a persistent, auditable session history.

**Highlights**: Custom PHI guardrail (SSN / DOB / MRN redaction) · Per-session JSON conversation store (STORE + FETCH, `array.append()` pattern) · HIPAA metadata enrichment on every stored turn · Compliance-first architecture · Three patient-service tools

---

### 2. [Mobile Customer Care Multi-Agent Hub](./Feature_Samples/Mobile-Customer-Care-Multi-Agent/)
**AIAgent Activity + List of Agents for Handoff + Invoke AI Agent Trigger + Multi-hop Handoff**

A mobile company's AI-powered customer support hub where one **AI Agent Activity** acts as an intelligent dispatcher with a configurable list of three specialist Agent Triggers: *BillingSpecialistAgent*, *TechnicalSupportAgent*, and *UpgradeAdvisorAgent*. Demonstrates the "List of Agents for Handoff" feature and contrasts non-deterministic AI routing with deterministic `InvokeAIAgentTrigger` routing side by side in the same app.

**Highlights**: AIAgent Activity as triage orchestrator · `agentHandoffs` list with three specialist targets · Multi-hop handoff (Technical → Upgrade) · Deterministic `callagent` path alongside non-deterministic AI routing · Six custom tool handlers with realistic mock data · PII guardrails on the billing agent

---

### 3. [Smart Supply Chain Assistant](./Feature_Samples/Smart-Supply-Chain-Assistant/)
**Agent Trigger + List of MCP Servers + Custom Tool**

A procurement intelligence assistant demonstrating two key features working together: the **List of MCP Servers** (connecting one Agent Trigger to two independently running Flogo MCP Servers simultaneously) and a **custom `CreatePurchaseOrder` tool** (a Flogo flow the LLM can call to write data back into the system). The agent queries live inventory and supplier data via MCP, then creates purchase orders through the custom tool — all in one natural language conversation.

**Highlights**: `mcpServers` list available on both Agent Activity and Agent Trigger · Two MCP server triggers in one Flogo app (ports 9091/9092) · Custom Flogo write tool alongside MCP read tools · Agent Trigger invoked via `callagent` from a WebSocket trigger · LLM confirms order details with user before calling `CreatePurchaseOrder` · Realistic supply chain mock data: 6 products, 4 suppliers, 4 purchase orders

---

### 4. [Travel Itinerary Planner with A2A Server](./Feature_Samples/Travel-Itinerary-Planner/)
**Agent Trigger + A2A Server + Remote Agents + Invoke AI Agent Trigger**

A conference travel coordination system demonstrating the **Agent-to-Agent (A2A) protocol** — two independent Flogo apps collaborating via HTTP. A reusable **TravelPlannerAgent** (A2A Server on port 9898) exposes flight search, hotel search, weather forecast, and itinerary building tools. An **EventTravelCoordinator** (Local Agent) adds event-specific intelligence (venue details, partner hotels, attendee registration) and delegates travel operations to the A2A Server via the `remoteAgents` list.

**Highlights**: `agentType: "A2A Server"` for reusable travel agent · `remoteAgents` list connecting Local Agent to remote A2A Server · `callagent` activity bridging REST trigger to Agent Trigger · Local + remote tools unified into one LLM toolset · Event-aware partner hotel recommendations with negotiated rates · Attendee registration with shuttle booking · Realistic mock data: 3 flights, 3 partner hotels, 5-day weather forecast

---

### 5. [AI-Powered Incident Triage Agent](./Feature_Samples/Ai-Triage-Agent/)
**AI Agent Activity + MCP Tools + ServiceNow Integration + Real-Time Dashboard**

An intelligent incident triage system that watches an integration middleware error stream and slashes ServiceNow ticket noise by ~90%. Each incoming error event is validated, reasoned over by a Flogo AI Agent, then acted on: the LLM decides whether the event is a new unique incident, a duplicate of an existing open ticket, or bad data — and calls the right MCP tool accordingly. For every new incident it also synthesises a resolution recommendation from past resolved tickets and attaches it immediately.

**Highlights**: AI Agent Activity with MCP tools for ServiceNow access · Semantic duplicate detection (not string matching) · Low-confidence guardrail (< 0.75 → new ticket + possible-duplicate note) · Resolution recommendations from historical tickets · Live browser dashboard with built-in error simulator · Supports Ollama (local), OpenAI, and Azure OpenAI

---

### 6. [Insurance Claims Processor with LLM Client Activity](./Feature_Samples/InsuranceClaimsProcessor/)
**LLM Client Activity + MCP Server + A2A Server + Sequential Chaining**

An insurance claims processing pipeline demonstrating the **LLM Client Activity** — a lightweight, stateless alternative to the AI Agent Activity for one-shot LLM inference. A REST API chains two LLM Client Activity calls: step 1 verifies policy coverage via an MCP Server, step 2 assesses fraud risk via an A2A Server agent, and the combined results produce an APPROVE/REVIEW/DENY recommendation. Three independent Flogo apps collaborate: orchestrator, policy MCP server, and fraud detection A2A agent.

**Highlights**: LLM Client Activity with dynamic LLM configuration (no pre-configured connection) · MCP Server integration for policy lookup and coverage check · A2A Server for fraud pattern analysis and risk scoring · Sequential chaining (`$activity[LookupPolicy].response` feeds Step 2) · PII redaction on the A2A agent · Stateless MCP server with tool annotations · Multi-dimensional fraud scoring with composite risk score

---

### 7. [Dynamic Semantic Tool Selection at Scale](./Feature_Samples/DynamicSemanticToolSelectionAtScale/)
**LLM Client Activity + AI Agent Activity + filteredToolNames + 3 MCP Servers (150 Tools)**

An IT Service Desk orchestrator that handles natural-language requests across **150 tools** spread over three MCP Servers using a **two-step tool selection pattern**. Step 1: an LLM Client Activity reads a text catalog of all 150 tool names and returns a JSON array of relevant tools. Step 2: an AI Agent Activity receives the filtered tool names via `filteredToolNames` and executes only those tools. Includes a comparison app (`ITServiceDeskDirect`) that sends all 150 tools directly — demonstrating the OpenAI 128-tool API limit that the two-step pattern solves.

**Highlights**: Two-step tool selection (LLMClient selector → Agent executor) · `filteredToolNames` input on AI Agent Activity · Text-based tool catalog bypasses API tool-count limits · 150 tools across 3 domains (Identity & Access, Infrastructure Monitoring, IT Ticketing) · Side-by-side comparison app proving the pattern is required at scale · Scales to hundreds or thousands of tools

---

### 8. [Scheduled Reasoning Agent](./Feature_Samples/ScheduledReasoningAgent/)
**LLM Client Activity + Timer Trigger + MCP Server + File Write + Send Mail**

A timer-triggered autonomous agent that fires every Monday at 8am, queries a Sales Data MCP Server, generates a structured analysis report, converts it to a professional styled HTML document via a third LLM call, saves it to disk, and emails it to stakeholders — all with zero human interaction. A REST trigger is also provided for on-demand testing. Demonstrates three-step LLM chaining with different temperatures per step, File Write for report persistence, and Send Mail for automated delivery.

**Highlights**: Timer trigger with cron scheduling (`0 0 8 ? * MON`) · Three chained LLM Client Activity calls (data fetch → analysis → HTML formatting) · Different temperatures per step (0.2, 0.5, 0.3) · File Write Activity saves styled HTML report · Send Mail Activity delivers via SMTP/TLS with HTML body and file attachment · MCP Server with 4 no-argument sales data tools · REST trigger for manual testing · Print-friendly HTML output (Save as PDF)

---

### 9. [IT Help Desk Advisor with Memory Conversation Store and Dynamic MCP/A2A Configuration](./Feature_Samples/LLMClient-Dynamic-Config-And-Memory/)
**LLM Client Activity + Memory Conversation Store + Dynamic mcpServerConfigs + Dynamic a2aServerConfigs**

A multi-turn IT help desk advisor demonstrating the **Memory Conversation Store** (in-memory multi-turn conversation history keyed by `conversationId`) and **Dynamic MCP/A2A Server Configuration** (`mcpServerConfigs` and `a2aServerConfigs` as activity inputs instead of connection-level settings). An employee describes a WiFi issue, receives KB-guided troubleshooting steps across multiple turns, and escalates to a support ticket — all within one continuous conversation.

**Highlights**: Memory Conversation Store with `memoryMaxSize: 20` and query-param `sessionId` as `conversationId` · Dynamic `mcpServerConfigs` input mapping (no MCP connection resource) · Dynamic `a2aServerConfigs` input mapping (no A2A connection resource) · Property-resolved server names and URLs for environment portability · Knowledge Base MCP Server with search and troubleshooting tools · A2A Ticket Service agent for escalation · Multi-turn conversation memory across WebSocket messages

---

### 10. [Drug Safety Intake Advisor — LLM Client Dynamic Auth](./Feature_Samples/LLMClient-Dynamic-Auth/)
**LLM Client Activity + Authenticated MCP Server + Authenticated A2A Server + Dynamic Auth Injection**

The authenticated counterpart to the IT Help Desk Advisor. A pharmacovigilance intake advisor triages an adverse event over WebSocket with one **LLM Client Activity** whose LLM provider, backend URLs, auth types and bearer tokens are all resolved from App Properties at runtime — no connection resource in the orchestrator. It reads product labeling and case history from a token-protected **MCP Server** (`API Key` auth, per-tool `scope`) and files ICSRs and E2B(R3) reports through a token-protected **A2A Server** (`Static Token`).

**Highlights**: `mcpServerConfigs` with `authType: Token` · `a2aServerConfigs` with `authType: Static Token` · Dynamic `llmConfiguration` · Memory Conversation Store keyed by `caseId` · Upgrade path to JWT scopes · Three apps (orchestrator, MCP server, A2A server)

---

### 11. [Agent Privilege IDs](./Feature_Samples/Agent-Privilege-IDs/)
**MCP Server JWT Auth + Per-Tool Scope + tokenInfo + AI Agent Activities with Their Own Identity**

Answers the question banks ask about AI agents: *"How do you manage privilege IDs for agents?"* Bank back-office agents each carry **their own JWT** (`sub` = privilege ID, `scp` = granted scopes). The **MCP Server trigger** validates it with `JWT Token` auth and hides tools the token isn't scoped for; a PostgreSQL agent registry re-checks every call (kill switch), limit changes need a named human approver, and every decision is audited. Two variants: [orchestrated](./Feature_Samples/Agent-Privilege-IDs/orchestrated/) (agent-to-agent security through scoped MCP tools) and [no-MCP](./Feature_Samples/Agent-Privilege-IDs/no-mcp/) (per-agent OAuth 2.0 clients behind an API gateway).

**Highlights**: `JWT Token` auth + per-tool `scope` + `$flow.tokenInfo.sub` · One JWT per AI Agent Activity · PostgreSQL agent registry and audit trail · Human-only approval · Orchestrator with no bank access of its own · OAuth 2.0 client-credentials variant

---

### 12. [Apartment Finder Agent](./Feature_Samples/Apartment-Finder-Agent/)
**AI Agent Activity + Flogo MCP Server (8 tools) + Send Mail Write Tool**

A renter describes what they want in plain English and an **AI Agent Activity** chains eight tools on a **Flogo MCP Server** — resolving a place to zip codes, shortlisting communities, comparing rent, amenities, proximity and crime data — then books a tour with a tool that **sends real email** to the renter and the leasing office. The recipient address of the community comes from a server-side `@conditional` lookup, never from the LLM.

**Highlights**: Memory Conversation Store keyed by `sessionId` · Stateless MCP Server with 8 tools · `#mapper` `@conditional` lookup · `#sendmail` side-effecting tool · Prompt-level scope and fair-housing guardrails · WebSocket chat front end

---

### 13. [Mortgage AI Processor](./Feature_Samples/mortgagedemo/)
**Flogo MCP Server (10 tools) + PostgreSQL + REST Mock APIs + EMS**

Flogo as an **MCP tool server** for autonomous mortgage assessment: read tools (applicant profile, credit score, valuation, debts, employment, DTI) and mutually-exclusive write tools (approve / escalate / decline + audit log). Claude Desktop or any MCP client chains them autonomously.

**Highlights**: 10 MCP tools · PostgreSQL reads and writes · REST mock backend app · Optional EMS escalation queue · Regulatory audit log

---

### 14. [Morning Briefing](./Feature_Samples/morning-briefing/)
**AI Agent Activity + REST Trigger + Timer Trigger + REST Data Gathering + JS Exec**

A workflow that gathers Slack messages, email, calendar events and reminders from four REST sources (Wiremock + MailHog mocks), assembles a prompt in JS Exec, and has an **AI Agent Activity** produce a prioritized briefing: 🔴 Needs Attention · 🟡 Important Today · 🟢 Awareness. Runs on demand over REST or every day at 7 AM on a timer.

**Highlights**: Timer trigger with cron (`0 7 * * *`) · Four REST reads with response schemas · JS Exec prompt builder · AI Agent Activity with an LLM provider connection · Docker-based mock services

---

### 15. [BeautyCo Retail Intelligence](./Feature_Samples/demo_retail/)
**Flogo MCP Server (12 tools) + PostgreSQL + REST Mock APIs + Audit Dashboard**

Flogo as the **MCP tool server** for a retailer: 12 AI-callable tools over loyalty, purchase history, beauty profiles (allergy flags), campaigns, inventory and store context, plus write tools for consultations, loyalty offers, marketing sequences and an audit log. Claude produces hyper-personalized in-store consultations from one prompt.

**Highlights**: 12 MCP tools · Allergy flags as hard constraints · Three seeded demo members (VIP, birthday, allergy) · REST mock backend app · Live audit dashboard

---

### 16. [Telecom Policy Knowledge Hub (RAG)](./Feature_Samples/Telecom-Policy-RAG-Vector-Store/)
**ChunkAndEmbedDocuments + ActiveSpaces Vector Upsert / Search / Delete + AI Agent Trigger**

A telecom customer-care policy assistant built on Retrieval-Augmented Generation. Policy documents (PDF, DOCX, Markdown, text) are chunked, embedded with OpenAI and stored in a TIBCO ActiveSpaces vector table. An **AI Agent Trigger** then answers care-agent questions from only the retrieved passages, citing the policy ID for every figure.

**Highlights**: Full document lifecycle (bulk-load, publish, search, retire, delete by key) · `ChunkAndEmbedDocuments` with File Paths and Text/Markdown sources · Vector Upsert / Search / Delete (Filter and Key) · Agent tool flow that embeds the question and searches the store · Validated document IDs before any delete filter · Python smoke test for the whole story

---

## Prerequisites

- **TIBCO Flogo® 3.0.0 or later** with the TIBCO Flogo® 3 VS Code extension. For more information, please refer to the [documentation](https://docs.tibco.com/pub/flogo/latest/doc/html/Default.htm#connectors/agentic-AI/agentic-AI-overview.htm)
- An API key for your chosen LLM provider (OpenAI, Gemini, or Anthropic)
- A WebSocket client for testing: [Flogo Chatbot](../Chatbot/) (included in the 2.x sample directory — see below) or [websocat](https://github.com/vi/websocat)
- **Some samples need more** — check each sample's README: **PostgreSQL 14+** and its ODBC driver connector prerequisite (Agent Privilege IDs, Mortgage AI Processor, BeautyCo Retail Intelligence), **Docker** (Morning Briefing mocks), an **MCP client** such as Claude Desktop (Mortgage, BeautyCo), and an **SMTP account** (Apartment Finder)

## Quick Start

1. Clone or download this repository.
2. Open a sample folder under `samples/Agentic_AI/Flogo3x/Feature_Samples/<sample-name>/` in VS Code with the TIBCO Flogo® 3 extension. The extension detects each Flogo 3 project (a folder containing `app.fgmd`).
3. Open each app's `.fgprops` file and set the App Properties for your environment (LLM provider, model, API key, ports, backend URLs).
4. Click the **Flogo 3** icon in the VS Code activity bar → in **RUNTIME EXPLORER**, add a Local Runtime with the **+** button, set any required environment variables, and **Save**.
5. In **FLOGO3: WORKSPACE APPS EXPLORER**, select an app module → right-click → **Run As Executable**. The native binary is produced in the app's `bin/` folder and logs stream to the integrated terminal.
6. Connect via the [Flogo Chatbot](../Chatbot/) or websocat to test any sample that exposes a WebSocket endpoint.

### Flogo Chatbot — Browser-Based WebSocket Test Client

A ready-to-use chat UI is included in the 2.x sample directory at [`../Chatbot/`](../Chatbot/) for testing any sample that exposes a WebSocket endpoint. It is a plain Node.js web app (not a Flogo project), so it is shared as-is by both the 2.x and 3.x samples:

```bash
cd samples/Agentic_AI/Chatbot
npm install
npm start
```

Open http://localhost:3000, enter the sample's WebSocket URL, **click the ↻ icon next to the URL box** to
apply it, then click **Connect**.

See each sample's individual `README.md` for detailed configuration and usage instructions.
