# Prompt and Structured Output Engineering Platform

A native Golang implementation exploring prompt engineering,
prompt templates, in-context learning, context engineering,
prompt chaining, structured LLM outputs, output validation
and prompt evaluation using Ollama.

## Business Problem

Enterprise applications integrating Large Language Models
require consistent, reusable and machine-readable responses.

Unstructured model responses make downstream application
integration difficult and can introduce unreliable processing.

This project explores practical techniques for constructing,
composing, orchestrating and processing LLM prompts and responses.

## Project Information

| Property              | Value              |
|-----------------------|--------------------|
| Project ID            | P017               |
| Current milestone     | V1.6               |
| Application version   | 1.6.0              |
| Language              | Golang             |
| IDE                   | GoLand             |
| Dependency management | Go Modules         |
| LLM runtime           | Ollama             |
| Model                 | llama3.2:3b        |
| HTTP client           | Go net/http        |
| JSON processing       | Go encoding/json   |
| Template engine       | Go text/template   |
| Testing               | Go testing package |
| Business domain       | Banking            |

## Learning Objectives

- LLM REST API integration
- LLM generation parameters
- Temperature, Top-K and Top-P sampling
- Prompt templates
- Dynamic variable injection
- Zero-shot prompting
- One-shot prompting
- Few-shot prompting
- In-context learning
- Role-based prompting
- Instruction-based prompting
- Context-based prompting
- Combined prompting
- Dynamic context injection
- Prompt composition
- Prompt chaining
- Task decomposition
- Sequential LLM orchestration
- Intermediate LLM responses
- Context propagation
- Structured JSON output
- Ollama JSON mode
- Constrained output generation
- JSON serialization and deserialization
- JSON-to-Go struct mapping
- Type-safe LLM integration
- Reusable prompt components
- Provider-independent LLM integration
- Software architecture and design principles

## Technology Stack

- Golang
- Go Modules
- GoLand
- Ollama
- llama3.2:3b
- Go net/http
- Go encoding/json
- Go text/template
- Go testing
- Git

## Architecture

```mermaid
flowchart TD
    A["Step 1: User"]
    A --> B["Step 2: CLI Application"]
    B --> C["Direct LLM Generation"]
    B --> D["Prompt Templates"]
    B --> E["Shot-Based Prompting"]
    B --> F["Role, Instruction and Context Engineering"]
    B --> G["Prompt Chain Orchestrator"]
    B --> H["Structured Output Workflow"]
    D --> I["Step 3: Template Engine"]
    E --> I
    F --> I
    G --> I
    H --> I
    I --> J["Step 4: Rendered Prompt"]
    C --> K["Step 5: LLM Client Interface"]
    J --> K
    K --> L["Step 6: OllamaClient"]
    L --> M["Step 7: Go HTTP Client"]
    M --> N["Step 8: Ollama - llama3.2:3b"]
    N --> O["Step 9: Generated Response"]
    O -->|" Intermediate chain stage "| G
    O -->|" Structured mode "| P["Step 10: JSON Deserialization"]
    O -->|" Text or final chain response "| R["Step 12: Display Result"]
    P --> Q["Step 11: Go Domain Struct"]
    Q --> R
    style I fill: #e3f2fd, stroke: #1976d2, color: #000
    style N fill: #fff3e0, stroke: #f57c00, color: #000
    style Q fill: #e8f5e9, stroke: #388e3c, color: #000
```

## V1.0 — Golang Project Foundation

- Golang installation and verification
- Go Modules configuration
- Application entry point
- Application metadata
- Project directory structure
- Essential unit tests

Status: Completed and verified.

## V1.1 — Ollama LLM Client and Generation Parameters

- Provider-independent LLM client interface
- Ollama REST API integration
- Native Go HTTP client
- JSON request and response processing
- Generation parameter configuration
- HTTP error handling
- Request timeout
- Mock HTTP server testing

Status: Completed and verified.

## V1.2 — Prompt Templates and Variable Injection

- Native Go text/template integration
- Reusable prompt template engine
- Dynamic template variable injection
- Missing variable validation
- Template rendering
- Banking complaint analysis example
- Independent unit tests

Status: Completed and verified.

## V1.3 — Zero-Shot, One-Shot and Few-Shot Prompting

- Zero-shot prompting
- One-shot prompting
- Few-shot prompting
- In-context learning
- Prompt strategy selection
- Reusable instructions
- Reusable labelled examples
- Dynamic complaint injection
- Consistent generation parameters
- Sequential strategy execution

Status: Completed and verified.

## V1.4 — Role, Instruction and Context Engineering

- Role-based prompting
- Instruction-based prompting
- Context-based prompting
- Combined prompting
- Dynamic context injection
- Reusable prompt components
- Runtime engineering mode selection
- Sequential execution of four prompting modes
- Independent unit tests

Status: Completed and verified.

## V1.5 — Prompt Composition and Chaining

- Prompt composition
- Sequential prompt chaining
- Task decomposition
- Explicit context propagation
- Complaint summarization
- Complaint classification
- Department recommendation
- Intermediate response management
- Consolidated chain result
- Fail-fast chain execution
- Independent unit tests

Status: Completed and verified.

## V1.6 — Structured JSON Output

- Ollama JSON mode
- Optional LLM output format parameter
- Structured JSON prompt
- JSON serialization
- JSON deserialization
- Typed Go domain struct
- JSON-to-struct mapping
- Malformed JSON handling
- JSON field type error handling
- Backward-compatible LLM requests
- Independent unit tests

Status: Implementation provided; verification pending.

## LLM Generation Parameters

| Parameter   | Value | Purpose                                          |
|-------------|------:|--------------------------------------------------|
| Temperature |   0.2 | Controls sampling randomness                     |
| Top-K       |    40 | Restricts sampling to the K most probable tokens |
| Top-P       |   0.9 | Restricts sampling using cumulative probability  |
| Num Predict |   150 | Maximum generated tokens                         |

Prompting strategies and chain stages use identical
generation parameters for consistent experimentation.

## Business Use Case

Analyze synthetic banking customer complaints through
summarization, classification and department recommendation.

| Category | Description                 | Department          |
|----------|-----------------------------|---------------------|
| BILLING  | Incorrect charges and fees  | Billing Operations  |
| FRAUD    | Unauthorized transactions   | Fraud Operations    |
| PAYMENTS | Payment and transfer issues | Payments Operations |
| SERVICE  | Customer service issues     | Customer Service    |

The application displays model-generated results
for educational purposes.

The application does not perform actual complaint routing,
execute financial transactions or access customer accounts.

## Prompt Engineering Techniques

| Technique          | Description                             |
|--------------------|-----------------------------------------|
| Zero-Shot          | Task instructions without examples      |
| One-Shot           | One labelled example                    |
| Few-Shot           | Multiple labelled examples              |
| Role-Based         | Assigns a domain-specific role          |
| Instruction-Based  | Defines explicit rules and constraints  |
| Context-Based      | Provides contextual information         |
| Combined           | Combines role, instructions and context |
| Prompt Composition | Combines reusable prompt components     |
| Prompt Chaining    | Connects sequential LLM tasks           |
| Structured Output  | Requests machine-readable responses     |

### Zero-Shot Prompting

Provides instructions without labelled examples.

```text
Classify the customer complaint.

Categories: BILLING, FRAUD, PAYMENTS, SERVICE.

Complaint: Someone used my card without permission.

Category:
```

### One-Shot Prompting

Provides one labelled example before the actual input.

```text
Example 1:
Complaint: I was charged an incorrect annual fee.
Category: BILLING

Complaint: Someone used my card without permission.
Category:
```

### Few-Shot Prompting

Provides multiple labelled examples before the actual input.

```text
Example 1:
Complaint: I was charged an incorrect annual fee.
Category: BILLING

Example 2:
Complaint: I noticed a purchase that I did not make.
Category: FRAUD

Example 3:
Complaint: My bank transfer failed.
Category: PAYMENTS

Example 4:
Complaint: The customer service agent was unhelpful.
Category: SERVICE

Complaint: Someone used my card without permission.
Category:
```

### In-Context Learning

In-context learning is the ability of an LLM to adapt
its responses based on instructions and examples
provided within its current input context.

It does not require retraining or updating model weights.

### Role-Based Prompting

Defines the identity or expertise of the model.

```text
Role:
You are an experienced banking complaint
classification specialist.
```

### Instruction-Based Prompting

Defines explicit rules for performing a task.

```text
Instructions:
- Bank-imposed charges belong to BILLING.
- Unauthorized purchases belong to FRAUD.
- Failed transfers belong to PAYMENTS.
- Customer service issues belong to SERVICE.
```

### Context-Based Prompting

Provides relevant information to support a task.

```text
Context:
The disputed charge is an annual card fee charged
by the bank, not a merchant purchase.
```

### Combined Prompting

Combines multiple prompt components.

```mermaid
flowchart TD
    A["Step 1: Shared Task Instruction"]
    A --> B["Step 2: Role Component"]
    B --> C["Step 3: Instruction Component"]
    C --> D["Step 4: Context Component"]
    D --> E["Step 5: Complaint Template"]
    E --> F["Step 6: Variable Injection"]
    F --> G["Step 7: Rendered Prompt"]
    G --> H["Step 8: LLM Inference"]
```

### System Prompt and User Prompt

A system prompt establishes model behavior,
identity and constraints.

A user prompt provides the task or request.

The current implementation combines these components
within a single prompt rather than using separate
API-level system and user messages.

### Prompt Composition

Prompt composition constructs prompts from reusable
components.

```go
const ClassificationTemplate = roleComponent +
classificationInstruction +
instructionComponent + `

Complaint summary: {{.Summary}}

Category:
`
```

### Prompt Chaining

Prompt chaining decomposes a complex task into
multiple sequential LLM tasks.

The output of one task becomes an input to a
subsequent task.

```mermaid
flowchart TD
    A["Step 1: Original Complaint"]
    A --> B["Step 2: Summary Prompt"]
    B --> C["Step 3: LLM Call 1"]
    C --> D["Step 4: Complaint Summary"]
    D --> E["Step 5: Classification Prompt"]
    E --> F["Step 6: LLM Call 2"]
    F --> G["Step 7: Category"]
    G --> H["Step 8: Routing Prompt"]
    D --> H
    H --> I["Step 9: LLM Call 3"]
    I --> J["Step 10: Recommended Department"]
    J --> K["Step 11: Consolidated Result"]
    classDef llm fill: #fff3e0, stroke: #f57c00, color: #000
    class C, F, I llm
```

### Context Propagation

Intermediate model responses are passed explicitly
between independent LLM requests.

| Stage          | Input                | Output                 |
|----------------|----------------------|------------------------|
| Summarization  | Original complaint   | Summary                |
| Classification | Summary              | Category               |
| Routing        | Summary and category | Recommended department |

### Architecture and Execution Patterns

| Property         | Implementation                  |
|------------------|---------------------------------|
| Architecture     | Pipeline Architecture           |
| Execution        | Sequential Prompt Chaining      |
| Orchestration    | Application-controlled workflow |
| Chain length     | Three LLM calls                 |
| Failure handling | Stop on first error             |
| Autonomous agent | Not implemented                 |

## Structured Output

Structured output constrains LLM responses to
a machine-readable format.

### Unstructured Response

```text
The complaint belongs to the FRAUD category
and should be routed to Fraud Operations.
```

### Structured JSON Response

```json
{
  "category": "FRAUD",
  "department": "Fraud Operations"
}
```

### Ollama JSON Mode

JSON generation is enabled using the format
parameter in the Ollama request.

```json
{
  "model": "llama3.2:3b",
  "prompt": "Classify the complaint and return JSON",
  "stream": false,
  "format": "json"
}
```

JSON mode constrains output syntax but does not
guarantee business correctness, required fields
or allowed category values.

### JSON Serialization

Go request structs are converted into JSON
before transmission to the Ollama API.

```go
Format string `json:"format,omitempty"`
```

The omitempty option excludes the format field
when its value is empty.

This preserves compatibility with existing text
generation workflows.

### JSON Deserialization

Generated JSON text is converted into a typed Go struct.

```go
type ComplaintResult struct {
Category   string `json:"category"`
Department string `json:"department"`
}
```

```go
json.Unmarshal([]byte(text), &result)
```

### Structured Output Execution Flow

```mermaid
flowchart TD

    A["Step 1: Customer Complaint"]
    A --> B["Step 2: Structured Prompt"]
    B --> C["Step 3: LLM Request with JSON Format"]
    C --> D["Step 4: Ollama JSON Mode"]
    D --> E["Step 5: Generated JSON Text"]
    E --> F["Step 6: json.Unmarshal"]
    F --> G{"Step 7: Parsing Successful?"}

    G -->|Yes| H["Step 8: ComplaintResult Struct"]
    G -->|No| I["Return Parsing Error"]

    H --> J["Step 9: Display Result"]

    style H fill:#e8f5e9,stroke:#388e3c,color:#000
    style I fill:#ffebee,stroke:#d32f2f,color:#000
```

### Two-Level JSON Processing

The integration processes two JSON layers.

| Layer      | Purpose                            |
|------------|------------------------------------|
| Outer JSON | Ollama API response                |
| Inner JSON | LLM-generated business information |

```mermaid
flowchart TD
    A["Step 1: Ollama HTTP Response"]
    A --> B["Step 2: Decode API Response"]
    B --> C["Step 3: Extract Generated JSON Text"]
    C --> D["Step 4: Deserialize Generated JSON"]
    D --> E["Step 5: Go Domain Struct"]
```

### JSON Mode and JSON Schema

JSON mode constrains output to JSON syntax.

JSON Schema additionally defines expected fields,
data types and structural constraints.

Schema enforcement and business validation are not
implemented in the current milestone.

## UML Class Diagram

```mermaid
classDiagram
    class Strategy {
        <<enumeration>>
        ZeroShot
        OneShot
        FewShot
    }

    class EngineeringMode {
        <<enumeration>>
        RoleBased
        InstructionBased
        ContextBased
        Combined
    }

    class PromptStrategyModule {
        +BuildPrompt(strategy, complaint) string, error
    }

    class PromptEngineeringModule {
        +BuildEngineeredPrompt(mode, complaint, caseContext) string, error
    }

    class PromptTemplates {
        +SummaryTemplate string
        +ClassificationTemplate string
        +RoutingTemplate string
        +StructuredComplaintTemplate string
    }

    class TemplateEngine {
        +Render(templateText, variables) string, error
    }

    class Application {
        +RunPromptTemplate(ctx, client) error
        +RunPromptStrategies(ctx, client) error
        +RunPromptEngineering(ctx, client) error
        +RunPromptChain(ctx, client) error
        +ExecutePromptChain(ctx, client, complaint) ChainResult, error
        +RunStructuredOutput(ctx, client) error
        +GenerateComplaintResult(ctx, client, complaint) ComplaintResult, error
    }

    class ChainResult {
        +Summary string
        +Category string
        +RoutingTeam string
    }

    class ComplaintResult {
        +Category string
        +Department string
    }

    class StructuredParser {
        +ParseComplaintResult(text) ComplaintResult, error
    }

    class Client {
        <<interface>>
        +Generate(ctx, request) Response, error
    }

    class OllamaClient {
        -baseURL string
        -model string
        -httpClient HttpClient
        +Generate(ctx, request) Response, error
    }

    class Request {
        +Prompt string
        +Options GenerationOptions
        +Format string
    }

    class Response {
        +Text string
    }

    Application ..> Client
    Application ..> PromptStrategyModule
    Application ..> PromptEngineeringModule
    Application ..> PromptTemplates
    Application ..> TemplateEngine
    Application ..> ChainResult
    Application ..> StructuredParser
    Application ..> ComplaintResult
    StructuredParser ..> ComplaintResult
    PromptStrategyModule ..> Strategy
    PromptStrategyModule ..> TemplateEngine
    PromptEngineeringModule ..> EngineeringMode
    PromptEngineeringModule ..> TemplateEngine
    Client <|.. OllamaClient
    Client ..> Request
    Client ..> Response
```

## UML Sequence Diagram

```mermaid
sequenceDiagram
    actor U as User
    participant A as Application
    participant T as TemplateEngine
    participant C as OllamaClient
    participant O as Ollama
    participant P as StructuredParser
    U ->> A: Step 1: Run --structured
    A ->> T: Step 2: Render structured prompt
    T -->> A: Step 3: Rendered prompt
    A ->> C: Step 4: Generate with Format=json
    C ->> O: Step 5: HTTP POST /api/generate
    O -->> C: Step 6: API response
    C -->> A: Step 7: Generated JSON text
    A ->> P: Step 8: ParseComplaintResult
    P ->> P: Step 9: json.Unmarshal
    P -->> A: Step 10: ComplaintResult struct
    A -->> U: Step 11: Display result
```

## Project Structure

```text
prompt-structured-output-engine/
├── main.go
├── go.mod
├── README.md
├── .gitignore
└── internal/
    ├── app/
    │   ├── app.go
    │   ├── app_test.go
    │   ├── prompt_strategy.go
    │   ├── prompt_strategy_test.go
    │   ├── prompt_engineering.go
    │   ├── prompt_engineering_test.go
    │   ├── prompt_chain.go
    │   ├── prompt_chain_test.go
    │   ├── structured_output.go
    │   └── structured_output_test.go
    ├── llm/
    │   ├── client.go
    │   ├── ollama.go
    │   ├── ollama_test.go
    │   └── ollama_format_test.go
    ├── prompt/
    │   ├── template_engine.go
    │   ├── template_engine_test.go
    │   ├── complaint_template.go
    │   ├── strategies.go
    │   ├── strategies_test.go
    │   ├── engineering.go
    │   ├── engineering_test.go
    │   ├── chain.go
    │   ├── chain_test.go
    │   └── structured.go
    └── structured/
        ├── complaint.go
        └── complaint_test.go
```

## Design Patterns and Principles

| Pattern or Principle   | Project Implementation                          | Benefit                  |
|------------------------|-------------------------------------------------|--------------------------|
| DTO                    | ComplaintResult, ChainResult, Request, Response | Structured data transfer |
| Data Mapping           | JSON-to-Go struct conversion                    | Typed domain information |
| Pipeline               | Sequential prompt chain                         | Task decomposition       |
| Compositional Design   | Reusable prompt components                      | Flexible construction    |
| Strategy Selection     | Runtime prompting modes                         | Behavior selection       |
| Adapter                | OllamaClient                                    | Provider abstraction     |
| Dependency Injection   | Client passed into application functions        | Loose coupling           |
| Dependency Inversion   | Application depends on llm.Client               | Provider independence    |
| Single Responsibility  | Dedicated structured parser                     | Focused responsibilities |
| Separation of Concerns | app, llm, prompt and structured packages        | Maintainability          |
| Encapsulation          | Private client fields and helpers               | Controlled access        |
| DRY                    | Shared templates and generateChainStep          | Reduced duplication      |
| Fail-Fast              | Stop on inference or parsing errors             | Avoid invalid processing |
| KISS                   | Native Go libraries                             | Reduced complexity       |
| Open/Closed Principle  | Provider abstraction                            | Extensibility            |

### Data Transfer Object Pattern

DTOs transfer structured information between
application components.

```go
type ComplaintResult struct {
    Category   string `json:"category"`
    Department string `json:"department"`
}
```

ChainResult consolidates intermediate LLM outputs.

```go
type ChainResult struct {
    Summary     string
    Category    string
    RoutingTeam string
}
```

Request and Response transfer information across
the LLM integration boundary.

### Data Mapping

Generated JSON is mapped to typed Go structs
using the standard encoding/json package.

```go
json.Unmarshal([]byte(text), &result)
```

This demonstrates data mapping and deserialization,
not a full database-oriented Data Mapper pattern.

### Pipeline Pattern

Processing is divided into sequential stages.

```mermaid
flowchart LR
    A["Step 1: Complaint"]
    B["Step 2: Summarization"]
    C["Step 3: Classification"]
    D["Step 4: Routing Recommendation"]

    A --> B --> C --> D
```

Intermediate outputs are passed explicitly
to subsequent stages.

### Compositional Design

Complex prompts are constructed using smaller
reusable components.

```go
const StructuredComplaintTemplate = roleComponent +
    instructionComponent + `

Classify the customer complaint and return JSON.
`
```

Benefits include reuse, maintainability and
reduced duplication.

This demonstrates composition as a design principle,
not the GoF Composite structural design pattern.

### Strategy Selection

Different prompting behaviors are selected at runtime.

```go
switch mode {
case RoleBased:
    templateText += roleComponent
case InstructionBased:
    templateText += instructionComponent
case ContextBased:
    templateText += contextComponent
case Combined:
    templateText += roleComponent
    templateText += instructionComponent
    templateText += contextComponent
}
```

The project uses simple conditional strategy selection
rather than a full polymorphic GoF Strategy Pattern.

### Adapter Pattern

OllamaClient adapts the Ollama REST API to a
provider-independent interface.

```go
type Client interface {
    Generate(
        ctx context.Context,
        request Request,
    ) (Response, error)
}
```

Provider-specific request serialization remains
inside the Ollama client.

### Dependency Injection

The LLM client is supplied externally.

```go
func GenerateComplaintResult(
    ctx context.Context,
    client llm.Client,
    complaint string,
) (structured.ComplaintResult, error)
```

This permits real and mock LLM clients.

### Dependency Inversion Principle

Application workflows depend on abstractions
rather than concrete LLM providers.

```mermaid
classDiagram
    class Application
    class Client {
        <<interface>>
    }
    class OllamaClient
    class MockClient

    Application ..> Client : depends on
    Client <|.. OllamaClient
    Client <|.. MockClient
```

### Single Responsibility Principle

Each component has a focused responsibility.

- Application: Coordinates workflows.
- TemplateEngine: Renders templates.
- BuildPrompt: Constructs shot-based prompts.
- BuildEngineeredPrompt: Constructs engineered prompts.
- ExecutePromptChain: Orchestrates sequential LLM stages.
- generateChainStep: Executes one chain stage.
- GenerateComplaintResult: Orchestrates structured generation.
- ParseComplaintResult: Deserializes generated JSON.
- OllamaClient: Communicates with Ollama.

### Separation of Concerns

The application separates responsibilities into packages.

- app: Application workflows and orchestration.
- llm: LLM integration and data models.
- prompt: Prompt construction and rendering.
- structured: Structured response parsing and domain objects.

### Encapsulation

Internal client configuration uses unexported fields.

```go
type OllamaClient struct {
baseURL    string
model      string
httpClient *http.Client
}
```

Internal execution helpers are also unexported.

### DRY — Don't Repeat Yourself

Shared instructions, role components and prompt execution
logic are defined once and reused across workflows.

The existing TemplateEngine and OllamaClient support
both unstructured and structured generation.

### Fail-Fast Principle

Invalid responses return an error immediately.

```go
if err != nil {
    return ComplaintResult{}, err
}
```

A failed response is not processed further.

### KISS — Keep It Simple

The project uses native Go libraries, small functions
and minimal abstractions.

JSON mode and JSON deserialization are implemented
without external dependencies.

### Open/Closed Principle

Additional LLM providers can implement the Client
interface without modifying application workflows.

The Format field extends request behavior without
changing the existing Generate method signature.

Individual providers must support the requested format.

The current prompting modes and fixed chain stages
still require modification when their behavior changes.

## Prerequisites

- Golang
- GoLand
- Git
- Ollama
- llama3.2:3b

## Verify Golang

```bash
go version
go env GOROOT GOPATH GOOS GOARCH
```

## Model Setup

```bash
ollama pull llama3.2:3b
ollama list
```

Start Ollama if it is not already running.

```bash
ollama serve
```

## Install Dependencies

```bash
go mod tidy
```

## Run Application

```bash
go run .
```

## Run LLM Demo

```bash
go run . --llm
```

## Run Prompt Template Demo

```bash
go run . --template
```

## Run Prompt Strategies Demo

```bash
go run . --strategies
```

Illustrative responses:

```text
Strategy: zero_shot
Response: FRAUD

Strategy: one_shot
Response: FRAUD

Strategy: few_shot
Response: FRAUD
```

## Run Prompt Engineering Demo

```bash
go run . --engineering
```

Illustrative responses:

```text
Mode: role_based
Response: FRAUD

Mode: instruction_based
Response: FRAUD

Mode: context_based
Response: BILLING

Mode: combined
Response: BILLING
```

## Run Prompt Chain Demo

```bash
go run . --chain
```

Illustrative response:

```text
Original Complaint: I noticed that someone used
my credit card yesterday without my permission.
Please investigate this transaction.

Summary: Customer reported an unauthorized
credit card transaction.

Category: FRAUD

Routing Team: Fraud Operations
```

## Run Structured Output Demo

```bash
go run . --structured
```

Illustrative generated JSON:

```json
{
  "category": "FRAUD",
  "department": "Fraud Operations"
}
```

Application output:

```text
Complaint: Someone used my credit card without permission.
Category: FRAUD
Department: Fraud Operations
```

Actual model responses may vary.

## Run Unit Tests

```bash
go test ./... -v
```

Expected total: 40 unit tests.

Unit tests do not require a running Ollama instance.

## Static Analysis

```bash
go vet ./...
```

## Format Code

```bash
go fmt ./...
```

## Build

```bash
go build ./...
```

## Limitations

- Intermediate LLM errors can affect subsequent chain stages.
- Sequential LLM calls increase latency and token usage.
- JSON mode does not guarantee business correctness.
- Missing fields and unexpected fields are not strictly validated.
- JSON null values are not explicitly rejected.
- JSON Schema validation is not implemented.
- Automatic retries are not implemented.
- Routing is an informational recommendation only.
- No autonomous agent execution is implemented.

## Project Roadmap

| Version | Milestone                                   | Status      |
|---------|---------------------------------------------|-------------|
| V1.0    | Golang Project Foundation                   | Completed   |
| V1.1    | Ollama LLM Client and Generation Parameters | Completed   |
| V1.2    | Prompt Templates and Variable Injection     | Completed   |
| V1.3    | Zero-Shot, One-Shot and Few-Shot Prompting  | Completed   |
| V1.4    | Role, Instruction and Context Engineering   | Completed   |
| V1.5    | Prompt Composition and Chaining             | Completed   |
| V1.6    | Structured JSON Output                      | In Progress |
| V1.7    | Schema and Go Struct Validation             | Pending     |
| V1.8    | Output Repair and Retry                     | Pending     |
| V1.9    | Prompt Registry and Versioning              | Pending     |
| V1.10   | Prompt Security and Guardrails              | Pending     |
| V1.11   | Prompt Evaluation and Benchmarking          | Pending     |
| V2.0    | REST API and Integrated UI                  | Pending     |

## References

- [Ollama Generate API](https://docs.ollama.com/api/generate)

## Disclaimer

This project is developed exclusively for educational
and learning purposes.

It is not intended for commercial use or production
deployment.

The implementation is a proof of concept designed to
demonstrate AI concepts, software architecture,
design patterns and engineering practices.

All business data used in this project is synthetic.
