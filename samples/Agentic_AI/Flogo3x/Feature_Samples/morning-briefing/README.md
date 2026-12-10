# Morning Briefing — Flogo Workflow (TIBCO Flogo® 3)

> This is the **TIBCO Flogo® 3** version of the [Morning Briefing](../../../Feature_Samples/morning-briefing/) sample.
> The app is a folder-based Flogo 3 project (a folder containing `app.fgmd`) instead of a single `.flogo` file.

A TIBCO Flogo® 3 implementation of the morning briefing concept described in
[*I built a morning briefing that reads my Slack, email, calendar and reminders*](https://www.stigterhq.nl/2026/05/i-built-a-morning-briefing-that-reads-my-slack-email-calendar-and-reminders/).

The workflow aggregates data from four sources, sends it to an LLM through the **AI Agent** activity, and produces a
prioritized markdown report in three tiers: 🔴 Needs Attention · 🟡 Important Today · 🟢 Awareness.

![Demo GIF](../../../Feature_Samples/morning-briefing/morning-briefing.gif)

*(Recorded with the 2.x version of the sample.)*

---

## Architecture

```
  ┌──────────────────────────────────────────────────────────────────────┐
  │                    morning-briefing Flogo App                        │
  │                                                                      │
  │  REST Trigger          Timer Trigger                                 │
  │  GET /api/morning-     Cron: 0 7 * * *                               │
  │  briefing              (7 AM daily)                                  │
  │       │                      │                                       │
  │       └──────────┬───────────┘                                       │
  │                  ▼                                                   │
  │           MorningBriefingMain Flow                                   │
  │                  │                                                   │
  │    ┌─────────────▼──────────────────────────┐                        │
  │    │           PHASE 1: GATHER              │                        │
  │    │                                        │                        │
  │    │  GetSlackMessages  ──► REST GET ───────┼──► Wiremock :8523      │
  │    │  GetEmails         ──► REST GET ───────┼──► MailHog  :8025      │
  │    │  GetCalendarEvents ──► REST GET ───────┼──► Wiremock :8523      │
  │    │  GetReminders      ──► REST GET ───────┼──► Wiremock :8523      │
  │    └────────────────────────────────────────┘                        │
  │                  │                                                   │
  │    ┌─────────────▼──────────────────────────┐                        │
  │    │       PHASE 2: PRIORITIZE              │                        │
  │    │                                        │                        │
  │    │  BuildBriefingPrompt (JS Exec)         │                        │
  │    │   → assemble user prompt from 4 sources│                        │
  │    │                                        │                        │
  │    │  GenerateBriefing (AI Agent) ──────────┼──► LLM (OpenAI)        │
  │    │   → system prompt + user prompt        │                        │
  │    │   → returns formatted briefing text    │                        │
  │    └────────────────────────────────────────┘                        │
  │                  │                                                   │
  │    ┌─────────────▼──────────────────────────┐                        │
  │    │         PHASE 3: OUTPUT                │                        │
  │    │                                        │                        │
  │    │  LogBriefing  ──► engine log           │                        │
  │    └────────────────────────────────────────┘                        │
  └──────────────────────────────────────────────────────────────────────┘
```

---

## Apps in This Sample

| Project Folder | Description |
|---|---|
| `morning-briefing` | REST trigger (`GET /api/morning-briefing`, port `9095`) + Timer trigger (cron `0 7 * * *`) → `MorningBriefingMain` flow: four REST reads, a JS Exec prompt builder and an AI Agent activity (`LLMConn` connection). |

The project folder contains an `app.fgmd` and is detected automatically by the TIBCO Flogo® 3 VS Code extension.

Other files:

```
morning-briefing/
├── infrastructure/
│   ├── docker-compose.yml           Wiremock + MailHog containers
│   └── wiremock/mappings/           Mock Slack, Calendar and Reminders API responses
└── scripts/
    ├── trigger-demo.py              Python demo trigger
    └── record-demo.ps1              ffmpeg screen recorder
```

---

## Prerequisites

| Tool            | Version    | Purpose                                |
|-----------------|------------|----------------------------------------|
| Docker Desktop  | ≥ 24.x     | Run Wiremock + MailHog containers      |
| TIBCO Flogo® 3 VS Code extension | 3.0.0+ | Design and run the Flogo 3 app |
| LLM API key     | —          | OpenAI by default (the `LLMConn` connection also supports Anthropic, Gemini, Azure OpenAI, Ollama and vLLM) |

---

## Setup & Run

### 1. Start the demo external services

```bash
cd infrastructure
docker compose up -d
```

Wait ~10 seconds, then verify:

```bash
# Wiremock (mock Slack, Calendar, Reminders)
curl http://localhost:8523/slack/messages

# MailHog HTTP API (email)
curl http://localhost:8025/api/v2/messages

# MailHog web UI
open http://localhost:8025
```

To populate demo emails in MailHog:
```bash
# Send a test email via SMTP
curl --url "smtp://localhost:1025" \
  --mail-from "alice@demo.com" \
  --mail-rcpt "you@demo.com" \
  --upload-file - <<EOF
From: alice@demo.com
To: you@demo.com
Subject: Q2 Budget Review — needs your sign-off

Hi, the Q2 budget spreadsheet is ready for your review and approval. Please respond by EOD today.
EOF
```

### 2. Set your LLM API key

Open this folder in VS Code with the TIBCO Flogo® 3 extension, open `morning-briefing/app.fgprops` and set:

| Property | Set to |
|---|---|
| `AgenticAI.LLMConn.API_Key` | your OpenAI API key (ships as an encrypted placeholder, shown as a password field) |
| `LLM_MODEL` | a model your key can use (ships as `gpt-5.5`) |

To use another provider, change `AgenticAI.LLMConn.LLM_Provider` (`OpenAI`, `Anthropic`, `Gemini`, `AzureOpenAI`,
`Ollama` or `vLLM` — case-sensitive) and `AgenticAI.LLMConn.LLM_Base_URL`.

### 3. Run the Flogo app

1. Click the **Flogo 3** icon in the VS Code activity bar → in **RUNTIME EXPLORER**, add a Local Runtime with the
   **+** button and **Save**.
2. In **FLOGO3: WORKSPACE APPS EXPLORER**, right-click `morning-briefing` → **Run As Executable**. The native binary
   is produced in the app's `bin/` folder and logs stream to the integrated terminal.

The app listens on port **9095** (configurable via the `App.Port` property).

### 4. Trigger a briefing

```bash
curl http://localhost:9095/api/morning-briefing
```

The REST call runs the flow on demand (the timer trigger runs it every day at 7 AM). The `LogBriefing` activity
writes the formatted markdown briefing to the engine log in the integrated terminal.

> The flow has no Return activity, so the REST call itself doesn't return the briefing in its response body. Read
> it from the log.

---

## App Properties Reference

All configurable values live in `morning-briefing/app.fgprops`.

| Property           | Default Value                                       | Description                           |
|--------------------|-----------------------------------------------------|---------------------------------------|
| `App.Port`         | `9095`                                              | Flogo REST server port                |
| `Slack.ApiUrl`     | `http://localhost:8523/slack/messages`              | Wiremock mock endpoint                |
| `Email.MailHogUrl` | `http://localhost:8025/api/v2/messages`             | MailHog API endpoint                  |
| `Calendar.ApiUrl`  | `http://localhost:8523/calendar/events`             | Wiremock mock endpoint                |
| `Reminders.ApiUrl` | `http://localhost:8523/reminders`                   | Wiremock mock endpoint                |
| `AgenticAI.LLMConn.LLM_Provider` | `OpenAI`                              | LLM provider of the `LLMConn` connection |
| `AgenticAI.LLMConn.LLM_Base_URL` | `https://api.openai.com/v1`           | LLM API base URL                      |
| `AgenticAI.LLMConn.API_Key`      | encrypted placeholder                 | **Replace this with your real key**   |
| `LLM_MODEL`        | `gpt-5.5`                                           | Model used by the AI Agent activity   |

The `OpenAI.*` properties (`OpenAI.ApiUrl`, `OpenAI.ApiKey`, `OpenAI.Model`, `OpenAI.MaxTokens`) are carried over
from the 2.x app and are not used by the flow.

---

## Flow Details

### MorningBriefingMain

| Step | Activity              | Type          | Description                                              |
|------|-----------------------|---------------|----------------------------------------------------------|
| 1    | `StartActivity`       | noop          | Flow entry point                                         |
| 2    | `GetSlackMessages`    | rest          | GET mock Slack messages (Wiremock)                       |
| 3    | `GetEmails`           | rest          | GET unread emails (MailHog)                              |
| 4    | `GetCalendarEvents`   | rest          | GET today's calendar (Wiremock)                          |
| 5    | `GetReminders`        | rest          | GET today's tasks/reminders (Wiremock)                   |
| 6    | `BuildBriefingPrompt` | jsexec        | Assemble user prompt text from all four data sources     |
| 7    | `GenerateBriefing`    | AI Agent      | Call the LLM with the system + user prompt               |
| 8    | `LogBriefing`         | log           | Print briefing to engine log                             |

Each REST activity declares a response schema (`responseBody`) matching the Wiremock / MailHog payloads, so
`BuildBriefingPrompt` can map the fields it needs.

### Triggers

| Trigger ID                      | Type  | Config                          |
|---------------------------------|-------|---------------------------------|
| `MorningBriefingRESTTrigger`    | REST  | GET /api/morning-briefing :9095 |
| `MorningBriefingTimerTrigger`   | Timer | Cron: `0 7 * * *` (7 AM daily) |

---

## Briefing Output Format

The AI produces a markdown report with these sections (empty sections are omitted):

```markdown
## 🔴 Needs Attention
- **@alice** is blocked waiting for PR #342 review — EOD deadline
- ⚠️ Expense report is 2 days overdue

## 🟡 Important Today
- Architecture Review at 11:00 — prep by reading API design doc in #platform
- 1:1 at 14:00 — update manager on Q2 OKR progress
- Q2 budget email from Alice needs sign-off reply

## Today's Schedule
| Time  | Meeting                     | Type      |
|-------|-----------------------------|-----------|
| 09:30 | Daily Standup               | Recurring |
| 11:00 | Architecture Review         | Meeting   |
| 14:00 | 1:1 with Manager            | 1:1       |

## Today's Tasks
- [ ] Review OKRs with team
- [ ] Send v2.3 release notes to stakeholders
- [ ] Call dentist
- [x] ⚠️ Submit Q2 expense report (OVERDUE 2 days)

## Unread Emails
- **Alice — Q2 Budget Review**: needs sign-off by EOD (needs-reply)

## Slack Activity
- **DM from Carol**: wants 5 min before architecture review — reply or decline
- **#releases**: v2.3 ready to ship tomorrow (FYI)

## 🟢 Awareness
- Platform maintenance tonight 22:00–23:00 UTC — no action needed
- Dave asked for Q2 metrics spreadsheet — low priority
```

---

## Connecting Real Data Sources

To replace demo mocks with live integrations, update the corresponding app property and
swap the mock URL for the real API endpoint:

| Source           | Real API                                              | Auth required          |
|------------------|-------------------------------------------------------|------------------------|
| Slack            | `https://slack.com/api/conversations.history`         | Bot OAuth token        |
| Outlook Email    | `https://graph.microsoft.com/v1.0/me/mailFolders/inbox/messages?$filter=isRead eq false` | Azure AD OAuth2 |
| Google Calendar  | `https://www.googleapis.com/calendar/v3/calendars/primary/events` | Google OAuth2 |
| Reminders        | `https://api.todoist.com/rest/v2/tasks?filter=today`  | Todoist API token      |

For authenticated APIs, add the required `Authorization` header to the corresponding REST activity in the designer.
If the real API returns a different payload shape, update that activity's response schema and the
`BuildBriefingPrompt` input schema to match.

---

## Troubleshooting

**Wiremock returns 404 for `/slack/messages`**
→ Check that `./wiremock/mappings/*.json` files are mounted correctly.
→ Run `docker compose logs wiremock` to see stub loading output.

**The LLM returns 401 Unauthorized**
→ `AgenticAI.LLMConn.API_Key` is still set to the placeholder value. Replace it with your real API key.

**The designer reports an invalid LLM provider**
→ `AgenticAI.LLMConn.LLM_Provider` is case-sensitive: use `OpenAI`, not `openai`.

**Port 9095 already in use**
→ Change the `App.Port` property in `app.fgprops` to any free port.

**Port 8523 already in use**
→ Update `docker-compose.yml` to use a different host port and update all three Wiremock property values accordingly.
