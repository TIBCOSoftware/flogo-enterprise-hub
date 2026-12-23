# **TIBCO Flogo® 3 Core & Connector Samples**

Build **enterprise integration flows** visually with **TIBCO Flogo® 3** — the low-code / no-code integration platform inside VS Code. These samples use the **Flogo 3 folder-based project format** (modular `app.fgmd`, `app.fgprops`, `flows/`, `triggers/`, `connections/`) and cover REST, gRPC, GraphQL, and SOAP API development; enterprise connectors for Salesforce, SAP, Oracle, PostgreSQL, Redis, Kafka, FTL, Google Cloud Storage, and more; flow design patterns; and unit testing — all without writing boilerplate code.

Each sample mirrors the path of its 2.x counterpart under [`../Flogo2x/`](../Flogo2x/) and has its own `README.md` with prerequisites and step-by-step run instructions (screenshot-free — steps only, so they stay accurate over time).

---

## Shared Library (Flogo 3 only)

| Sample | Description |
|--------|-------------|
| [Retail Order Hub](./Shared-Library/Retail-Order-Hub/) | Online-store order logic written once in a shared library (`.fglib`) and exposed twice: as a REST API configured from the library's API spec, and as MCP tools for AI assistants. PostgreSQL-backed; shows library flows, connection, spec and properties, branching, error handling, conditional array items and unit tests |

---

## API Development

| Sample | Protocol | Description |
|--------|----------|-------------|
| [REST Basic](./API-Development/REST/Basic/) | REST | REST trigger and InvokeRestService activity with API spec import, response code branching, and header management |
| [REST OAuth2 — Google Tasks](./API-Development/REST/rest-client-auth-OAuth2/) | REST | OAuth2 authentication flow with Google Tasks API |
| [gRPC with TLS](./API-Development/gRPC/all-tls/) | gRPC | Bidirectional gRPC client and server with mutual TLS authentication |
| [GraphQL Basic](./API-Development/graphQL/Basic/) | GraphQL | GraphQL server using the GraphQL Trigger with schema defined via App-Level Spec |
| [SOAP Basic](./API-Development/SOAP/Basic/) | SOAP | Order service published from a WSDL with the Receive SOAP Request trigger, and a REST API that calls it with the Invoke SOAP Service activity |

---

## Connectors

### Azure
| Sample | Description |
|--------|-------------|
| [Azure Data Factory](./Connectors/Azure/AzureDataFactory/) | Create and use Azure Data Factory activities for cloud-based data integration |
| [Azure Service Bus](./Connectors/Azure/AzureSericeBus/) | Azure Service Bus messaging integration (queue receive, topic subscribe, publish) |

### CRM — Salesforce
| Sample | Description |
|--------|-------------|
| [Salesforce Upsert & Change Data Capture](./Connectors/CRM/Salesforce/SalesforceUpsertAndChangeDataCapture/) | Upsert bulk records and subscribe to Change Data Capture events |
| [Salesforce Bulk API](./Connectors/CRM/Salesforce/Salesforce_BulkAPISample/) | Bulk query operations and job status monitoring |

### Databases
| Sample | Description |
|--------|-------------|
| [Oracle DB — Cluster Deployment](./Connectors/Databases/OracleDB_clusterDeployment/) | Oracle Database stored procedure calls and CRUD activities |
| [Oracle DB — Container Deployment](./Connectors/Databases/OracleDatabase/) | Deploy and run the Flogo Oracle DB app in Docker and Kubernetes (minikube) |
| [PostgreSQL CRUD](./Connectors/Databases/PostgreSQL-CRUD/) | Insert, update, delete, and query operations with TLS/SSL authentication |
| [Redis](./Connectors/Databases/Redis/) | Redis Sets group commands |

### Google Cloud
| Sample | Description |
|--------|-------------|
| [Google Cloud Storage CRUD](./Connectors/GoogleCloudStorage/) | Full bucket/object lifecycle — create, upload, list, get, update, delete — on Google Cloud Storage |
| [Google Connection — Override Service Account Key](./Connectors/GoogleConnection/OverrideServiceAccountKey/) | Google Cloud Storage CRUD using a Google connection with a runtime-overridable service account key |

### Messaging
| Sample | Description |
|--------|-------------|
| [EMS Request-Reply](./Connectors/Messaging/EMS/RequestReply/) | TIBCO Enterprise Message Service request-reply over a topic, with message properties |
| [Kafka Producer-Consumer](./Connectors/Messaging/Kafka/Basic-producer-consumer-flow/) | Basic Kafka publish-subscribe pattern |
| [FTL Publish-Subscribe](./Connectors/Messaging/FTL/PublishSubscribe/) | TIBCO FTL publish/subscribe with binary file transfer (Opaque format) |

### SAP
| Sample | Description |
|--------|-------------|
| [SAP S/4HANA](./Connectors/SAP_Connectors/SAPS4HANA/) | CRUD activities using the SAP S/4HANA connector |

---

## Flow Design Concepts

| Sample | Description |
|--------|-------------|
| [Hello World](./Flow-design-concepts/hello-world/) | Simple HTTP trigger that prints and returns a greeting — start here |
| [App Hooks](./Flow-design-concepts/appHooks/) | Application startup and shutdown hooks with a ReceiveHTTPMessage trigger |
| [Branching & Error Handling — Null/Empty JSON](./Flow-design-concepts/branching-errorhandling/flogo.sample.error_handling_emptyNullObjects/) | Branch-level error handling for null, empty, and invalid JSON objects/arrays |
| [REST Branching & Error Handling](./Flow-design-concepts/branching-errorhandling/flogo.sample.rest_branching_error_handling/) | REST flow with conditional branching and error handling |
| [Shared Data](./Flow-design-concepts/shared-data/) | Share runtime data within a flow or across flows using the SharedData activity |
| [Subflow Basic](./Flow-design-concepts/subflow-basic/) | Call subflows and detached invocation subflows from a parent flow |

---

## Mapping & Arrays

| Sample | Description |
|--------|-------------|
| [Conditional Mappings (if-else)](./Mapping-Arrays/if-else/) | Conditional data mappings using if-else blocks across flows and subflows |

---

## Unit Testing

| Sample | Description |
|--------|-------------|
| [Play Testcase — Flow Debugger](./Unit-Testing/PlayTestcase-flowDebugger/) | Test and debug activities in play mode — inspect input/output data and detect errors without building |
| [Unit Testing Basic](./Unit-Testing/UnitTesting-basic/) | Test individual flows in isolation to verify behavior and catch issues early |

---

## Miscellaneous

| Sample | Description |
|--------|-------------|
| [Custom Go Code](./Miscellaneous/Custom%20Go%20Code/) | Call your own Go functions from a flow with the Go Code activity: a Local module in the project's `gocode` folder, a public External module, and Go code that uses the activity's logger, `context.Context` and the tracing context |

---

## Prerequisites

- **Microsoft Visual Studio Code** with the **TIBCO Flogo® 3 Extension** installed
- **TIBCO Flogo® 3.0.0** or later
- **Connector-specific requirements:**
  - Oracle samples: Oracle Instant Client libraries (plus `libaio`) at runtime
  - PostgreSQL: PostgreSQL server with TLS certificates
  - Salesforce: Salesforce developer account and connected app (OAuth)
  - Azure: Azure subscription and Service Bus / Data Factory credentials
  - EMS: TIBCO Enterprise Message Service broker (`EMS_HOME` set on the local runtime)
  - Kafka: Kafka broker (local or cloud)
  - FTL: TIBCO FTL server / realm (`TIBFTL_ROOT` set to build)
  - SAP: SAP S/4HANA system with the RFC SDK
  - Redis: Redis server instance
  - Google Cloud Storage: a GCP service account key with Cloud Storage permissions
  - Custom Go Code: Go on the `PATH`, and access to the Go module proxy for the External module

## Quick Start

1. Open the sample's **project folder** (the folder containing `app.fgmd`) in VS Code with the Flogo 3 extension.
2. Open the `.fgprops` file and configure the app properties / connection settings for your environment.
3. Create and select a **Local Runtime** — click the **Flogo 3** icon → in **RUNTIME EXPLORER** add a runtime with the **+** button, set any required env (e.g. `EMS_HOME`), and **Save**.
4. In the **FLOGO3: WORKSPACE APPS EXPLORER**, select the app module → right-click → **Run As Executable**. The binary is produced in `bin/` and logs appear in the integrated terminal.

See each sample's individual `README.md` for detailed configuration and usage instructions.

---

## Feedback

Please contact us at [integration-pm@tibco.com](mailto:integration-pm@tibco.com) with any queries, feedback, or comments.

---

<!-- SEO Keywords: TIBCO Flogo 3, Integration Flows, REST API, gRPC, GraphQL, Enterprise Connectors, Low-Code Integration, No-Code integration platform, Visual Flow Designer, Salesforce Connector, SAP S/4HANA, Oracle Database, PostgreSQL, Redis, Kafka, TIBCO FTL, Google Cloud Storage, Azure Service Bus, TIBCO EMS, API Development, Microservices, Event-Driven Architecture, Unit Testing, VS Code Extension, Flogo 3 folder-based project, Agentic AI Use Cases, MCP Use Cases, Build MCP Server, Zero-Code MCP Server, No-Code MCP Server, No-Code Agent Builder, Zero-Code Agent Builder, Best Integration Tool, Fastest Integration Tool, Most Performant Integration Tool, High-Performance Integration -->

**Topics:** `REST API` · `gRPC` · `GraphQL` · `Enterprise Connectors` · `Low-Code` · `Flogo 3`

**Hashtags:** #AgenticAI #AgenticAIUseCases #AIAgents #NoCodeAgentBuilder #MCP #MCPServer #ModelContextProtocol #ZeroCodeMCP #BuildMCPServer #LLMOrchestration #EnterpriseIntegration #TIBCOFlogo
