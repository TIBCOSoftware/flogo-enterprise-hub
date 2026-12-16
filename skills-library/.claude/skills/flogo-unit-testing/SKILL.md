---
name: flogo-unit-testing
description: Create and run unit tests for Flogo apps — test files, test cases with flow inputs, assertions on flow outputs, test suites, and test execution with result verification
user-invocable: true

---

> **Preflight (only needed when building / running tests):** run `flogobuild version && flogobuild list-context && go version` first (see AGENT.md → Prerequisites and preflight, or `preflight.py --need build`). `flogobuild` (Flogo App Build CLI) is downloaded from the [TIBCO downloads page](https://www.tibco.com/downloads/11810) (not bundled in the VS Code extension), and building Flogo apps requires the Go runtime ([go.dev/dl](https://go.dev/dl/)).

## 0. Configuration

> **All environment-specific values are defined in [config.md](../config.example.md).**
> Read that file first for `FLOGO_APPS_DIR`, `FLOGOBUILD_PATH`, `FLOGOBUILD_CONTEXT_NAME`, etc.

This skill creates unit tests for Flogo applications, runs them, and verifies all assertions pass.
It uses `fda` (`flogodesign-cli`) to create test cases, mocks, assertions and test suites,
then uses `flogobuild test-app` to execute the tests. It works for **Flogo 2.x and 3.x** — the same `fda` test
tasks serve both (2.x keeps tests in `<App>.flogotest`; 3.x keeps them in `flows/<Flow>.fgtest` and
`tests/<Suite>.fgtestsuite`, and ignores `--test-file`). `fda …` below is shorthand for `"$FDA" …` (see the `fda` skill).

---

## 1. Inputs

The user must provide:
- **Flogo app file path** — the `.flogo` file to test
- **Flows to test** — which flows need test cases (or test all flows)
- **Test data** — sample input values for each flow (or derive from the API spec / activity configs)

---

## 2. Build Sequence

All `fda` commands take `-f <app>` (2.x: `<AppName>.flogo`; 3.x: the project folder). `<case>` is
`<Flow>:<Case>` or a case name that is unique across flows.

### Step 1 — Analyze the app to identify flows and their inputs/outputs

```bash
fda dp -f <app>                       # flows
fda dt --flow <FlowName> -f <app>     # what this flow can be tested with (inputs, activities that can be mocked/skipped)
fda dt --activity <Activity> -f <app> # what one activity can be mocked with
```

For each flow, determine its input types (`metadata.input`: pathParams, body, headers, …), its output
types (`metadata.output`: code, data) and what the Return/Reply activity returns.

### Step 2 — Create the test file (optional)

`ctc`, `cts` and the other test tasks create the test file on demand, so this step is only needed to create it
up front: `fda ctf [<FlowName> (3.x)] -f <app>` (2.x: `<AppName>.flogotest` beside the `.flogo`).

### Step 3 — Create test cases for each flow

```bash
fda ctc <Case> <Flow> "<Description>" '<flowInputsJSON>' -f <app>
fda ctc <Case> <Flow> "<Description>" --flow-input-file <path.json> -f <app>   # inputs from a file
```

`flowInputsJSON` is written to the test case **exactly as given** — pass the flow's input shape directly
(e.g. `{"pathParams":{"isbn":"1451648537"}}` for a GET, `{"body":{...}}` for a POST). No post-edit of the
test file is needed. Re-running `ctc` for an existing case needs `--force`.

### Step 4 — Mock, skip and assert

Mock what must not really run (LLM, database, email, outbound REST) and assert on the flow output.

```bash
# Mock an activity's outputs (or an error); mock-json is the activity's output object
fda cmock <case> <Activity> MOCK_ON_OP '{"Output":{"records":[{"id":1}]}}' -f <app>
fda cmock <case> <Activity> MOCK_ON_ERR '{"message":"db down"}' -f <app>
fda cmock <case> <Activity> MOCK_ON_OP --jsonFile <mock.json> -f <app>
fda cmock <case> flowInputs --path pathParams.id '"42"' -f <app>        # set/override one flow-input value

# Skip an activity that has no outputs (e.g. a log)
fda skip <case> <Activity> -f <app>

# Assertions: <case> <flowOutputs|Activity> <ASSERT_ON_OP|ASSERT_ON_ERR> <name> <expression>
fda cass <case> flowOutputs ASSERT_ON_OP AssertOnCode '$.code == 200' -f <app>
fda cass <case> flowOutputs ASSERT_ON_OP AssertOnISBN '$.data.isbn == "1451648537"' -f <app>
fda cass <case> flowOutputs ASSERT_ON_OP NotServerError '$.code != 500' -f <app>
fda cass <case> <Activity> ASSERT_ON_ERR AssertOnErr '<expression>' -f <app>   # error-path case
```

- `<case>` is the case name (or `<Flow>:<Case>`), `$.` is JSONPath into the flow output.
- `==` and `!=` both work; `!=` is stored unescaped (no manual fix needed).
- `--replace (-R)` overwrites an existing mock/assertion of the same name; `--force (-F)` bypasses a conflict check.
- Good cases per flow: the happy path, an empty/negative input, and — if the flow has an error handler — a
  `MOCK_ON_ERR` case asserting the handler's reply.

### Step 5 — Create a test suite and add the cases

```bash
fda cts <SuiteName> -f <app>
fda ats <case> <SuiteName> -f <app>          # repeat per case
```

### Maintaining tests (no need to delete and recreate)

| Task | Command |
|---|---|
| Rename / re-describe a case | `fda utc <case> --name <new> --description "<d>" -f <app>` |
| Copy a case (e.g. reuse inputs for an error-path variant) | `fda cptc <case> <newCase> -f <app>` |
| Remove an assertion | `fda rass <case> <Target> <assertionName> -f <app>` |
| Remove a mock / flow inputs | `fda rmock <case> <Target> [--path a.b] -f <app>` |
| Reset an activity / flowOutputs to Execute (default) | `fda rtm <case> <Target> -f <app>` |
| Take a case out of a suite | `fda rtcs <case> <SuiteName> -f <app>` |
| Delete a case (and from all suites) | `fda rtc <case> -f <app>` |
| Delete a suite (cases kept) | `fda rts <SuiteName> -f <app>` |

`<Target>` is a single word: an activity name, or the literal `flowOutputs` (for `rass` / `rtm`) or `flowInputs` (for `rmock`). Never write the alternatives with a `|` in a real command — the shell would treat it as a pipe.

### Step 6 — Verify the test file

```bash
fda dt -f <app>
```

This prints the test suites, test cases, flow inputs, mocks and assertions for verification.

### Step 7 — Run the test suite

**Flogo 2.x** — `-a` is the `.flogo` file and `-f` is the `<AppName>.flogotest` that `fda` wrote (command below).

**Flogo 3.x** — `test-app` needs one exported test file, so export it from the project folder first, then pass it with `-f`
(the app, `-a`, is the project folder):

```bash
# 1. export <AppName>.flogo3 + <AppName>.flogotest3 from the project folder
"<FLOGOBUILD_PATH>" export deployment-app-file -a <AppFolder> -t -c <FLOGOBUILD_CONTEXT_NAME> -o <ExportDir>
# 2. run the suite against the exported test file
"<FLOGOBUILD_PATH>" test-app -c <FLOGOBUILD_CONTEXT_NAME> -a <AppFolder> -f <ExportDir>/<AppName>.flogotest3 \
  -t <TestSuiteName> -d <OUTPUT_DIRECTORY> -o <AppName>.testresult
```

Re-export after every change to the tests. An orchestrator's test engine resolves its A2A agent cards at start-up,
so start the Agents app before running the orchestrator's suite.

2.x command:

```bash
"<FLOGOBUILD_PATH>" test-app \
  -c <FLOGOBUILD_CONTEXT_NAME> \
  -a <AppName>.flogo \
  -f <AppName>.flogotest \
  -t <TestSuiteName> \
  -d <OUTPUT_DIRECTORY> \
  -o <AppName>.testresult
```

**Parameters:**
- `-c` — Flogobuild context name
- `-a` — The Flogo application (2.x: the `.flogo` file; 3.x: the project folder)
- `-f` — The test file (2.x: `.flogotest`; 3.x: the exported `.flogotest3`)
- `-t` — Comma-separated list of test suites to run
- `-d` — Output directory for test results (**must be an absolute path** on Windows, e.g. `<absolute-path-to>/test-results` — for example resolve `<FLOGO_APPS_DIR>/../test-results` to its absolute path)
- `-o` — Output filename for the test result (flogobuild appends `.testresult` extension automatically)

Example:
```bash
"<FLOGOBUILD_PATH>" test-app \
  -c <FLOGOBUILD_CONTEXT_NAME> \
  -a flogorestservice4.flogo \
  -f flogorestservice4.flogotest \
  -t BookstoreTestSuite \
  -d <absolute-path-to>/test-results \
  -o flogorestservice4.testresult
```

### Step 8 — Verify the test results

Read the test result file and verify:
- `result.failedSuites` is `0`
- Each `suiteResult.failedTests` is `0`
- Each assertion has `status: "pass"`
- Each `testResult.failedAssertions` is `0`

Print a summary table showing:
- Suite name, total tests, passed/failed
- Per test case: total assertions, passed/failed
- Any failed assertions with their expression and evaluated value

---

## 3. Test File Structure (`.flogotest`, 2.x)

> 3.x stores the same content per flow in `flows/<Flow>.fgtest` and per suite in `tests/<Suite>.fgtestsuite`; don't hand-edit either — use the `fda` test tasks.

```json
{
  "suites": {
    "<SuiteName>": {
      "id": "<SuiteName>",
      "name": "<SuiteName>",
      "disabled": false,
      "tests": [
        "<flowName>:<TestCaseName>",
        "<flowName>:<TestCaseName>"
      ]
    }
  },
  "tests": {
    "<flowName>:<TestCaseName>": {
      "name": "<TestCaseName>",
      "flowId": "flow:<flowName>",
      "flowName": "<flowName>",
      "disabled": false,
      "description": "<description>",
      "flowInputs": {
        // For GET flows: {"pathParams": {"param": "value"}}
        // For POST flows: {"body": {<request body fields>}}
      },
      "flowOutputs": {
        "type": "ASSERT_ON_OP",
        "assertions": {
          "<AssertionName>": {
            "name": "<AssertionName>",
            "valueAssertion": "<expression>"
          }
        }
      }
    }
  },
  "type": "flogo:unittest",
  "model": "1.1.1",
  "app": {
    "name": "<AppName>",
    "version": "1.0.0"
  }
}
```

---

## 4. Test Result Structure (`.testresult`)

```json
{
  "report": {
    "suites": [
      {
        "suiteName": "<SuiteName>",
        "testCases": [
          {
            "testName": "<TestCaseName>",
            "flowName": "<flowName>",
            "activities": [
              {
                "name": "Flow Output",
                "assertionResult": [
                  {
                    "name": "<AssertionName>",
                    "status": "pass",
                    "message": "Comparison success",
                    "expression": "<expression>",
                    "expressionEvaluated": "<actual comparison>"
                  }
                ],
                "activityStatus": "pass",
                "type": "Assert On Outputs"
              }
            ],
            "testResult": {
              "totalAssertions": 2,
              "executedAssertions": 2,
              "failedAssertions": 0,
              "successAssertions": 2,
              "flowExecuted": true
            }
          }
        ],
        "suiteResult": {
          "totalTests": 2,
          "failedTests": 0
        }
      }
    ]
  },
  "result": {
    "totalSuites": 1,
    "failedSuites": 0
  }
}
```

---

## 5. Assertion Expression Reference

| Expression | What it checks |
|---|---|
| `$.code == 200` | Flow output HTTP status code equals 200 |
| `$.code == 201` | Flow output HTTP status code equals 201 |
| `$.code != 999` | Flow output HTTP status code is not 999 |
| `$.data.fieldName == "value"` | Specific field in response data |
| `$.data.fieldName != "wrongValue"` | Field does not equal a value |
| `$.data.message == "text"` | Response message field |
| `$.data.isbn == "1234"` | Specific field match |

- Use `$.` prefix for JSONPath into the flow output
- `$.code` — the HTTP response code from the reply activity
- `$.data.*` — fields from the reply activity's data mapping
- String values must be quoted with escaped quotes: `"value"` becomes `\"value\"` in JSON
- Numeric values are unquoted: `$.code == 200`
- Both `==` and `!=` are supported and stored as written (no escaping fix needed)

---

## 6. Complete Workflow Summary

| Step | Tool | Action |
|------|------|--------|
| 1 | `fda` | Analyze app — flows, inputs, outputs (`dp`, `dt`) |
| 2 | `fda` | Create test file (`ctf`) — optional, created on demand |
| 3 | `fda` | Create test cases with flow inputs (`ctc`) |
| 4 | `fda` | Mock / skip activities (`cmock`, `skip`) and add assertions (`cass`) |
| 5 | `fda` | Create suite and add cases (`cts`, `ats`) |
| 6 | `fda` | Verify (`dt`) |
| 7 | `flogobuild` | Run tests (`test-app`) |
| 8 | Read | Verify all assertions pass in the result file |

Fix or reshape tests with `utc`, `cptc`, `rass`, `rmock`, `rtm`, `rtcs`, `rtc`, `rts` instead of recreating them.

**Always complete all steps.** Create tests, run them, and verify results every time. Never hand-edit the test files.

**CRITICAL: ALWAYS create test cases for EVERY flow in the app.** Count the flows from `dp` and make sure each has at least one test case that validates its business logic.
