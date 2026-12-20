# Prompt and Structured Output Engineering Platform

A native Golang implementation exploring prompt engineering,
prompt templates, in-context learning, context engineering,
prompt chaining, structured LLM outputs, output validation
and prompt evaluation using Ollama.

## Business Problem

Enterprise applications integrating Large Language Models
require consistent, reusable and predictable prompts.

Complex tasks executed through a single prompt may produce
inconsistent outputs and make errors difficult to isolate.

This project explores practical techniques for constructing,
composing and orchestrating LLM prompts.

## Project Information

| Property              | Value              |
|-----------------------|--------------------|
| Project ID            | P017               |
| Current milestone     | V1.5               |
| Application version   | 1.5.0              |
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
- Intermediate LLM responses
- Sequential LLM orchestration
- Context propagation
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
    E --> E1["Zero-Shot"]
    E --> E2["One-Shot"]
    E --> E3["Few-Shot"]
    F --> F1["Role-Based"]
    F --> F2["Instruction-Based"]
    F --> F3["Context-Based"]
    F --> F4["Combined"]
    D --> H["Step 3: Template Engine"]
    E1 --> H
    E2 --> H
    E3 --> H
    F1 --> H
    F2 --> H
    F3 --> H
    F4 --> H
    G --> H
    H --> I["Step 4: Rendered Prompt"]
    C --> J["Step 5: LLM Client Interface"]
    I --> J
    J --> K["Step 6: OllamaClient"]
    K --> L["Step 7: Go HTTP Client"]
    L --> M["Step 8: Ollama - llama3.2:3b"]
    M --> N["Step 9: Generated Response"]
    N --> O["Step 10: Display Result"]
    N -->|" Intermediate result in chain mode "| G
    style H fill: #e3f2fd, stroke: #1976d2, color: #000
    style M fill: #fff3e0, stroke: #f57c00, color: #000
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

Status: Implementation provided; verification pending.

## LLM Generation Parameters

| Parameter   | Value | Purpose                                          |
|-------------|------:|--------------------------------------------------|
| Temperature |   0.2 | Controls sampling randomness                     |
| Top-K       |    40 | Restricts sampling to the K most probable tokens |
| Top-P       |   0.9 | Restricts sampling using cumulative probability  |
| Num Predict |   150 | Maximum generated tokens                         |

All prompting strategies and chain stages use
identical generation parameters.

## Business Use Case

Analyze synthetic banking customer complaints through
summarization, classification and department recommendation.

| Category | Description                 | Department          |
|----------|-----------------------------|---------------------|
| BILLING  | Incorrect charges and fees  | Billing Operations  |
| FRAUD    | Unauthorized transactions   | Fraud Operations    |
| PAYMENTS | Payment and transfer issues | Payments Operations |
| SERVICE  | Customer service issues     | Customer Service    |

Model responses are displayed for educational purposes.

The application does not perform actual complaint routing,
execute financial transactions or access customer accounts.

Automated accuracy evaluation and output validation
are not implemented in the current milestone.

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
| Prompt Chaining    | Connects multiple sequential LLM tasks  |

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

| Property         | Implementation                   |
|------------------|----------------------------------|
| Architecture     | Pipeline Architecture            |
| Execution        | Sequential Prompt Chaining       |
| Orchestration    | Application-controlled execution |
| Workflow length  | Three LLM calls                  |
| Failure handling | Stop on first error              |
| Autonomous agent | Not implemented                  |

The application determines the sequence of LLM calls.
The model does not dynamically select the next task.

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
        -generateChainStep(ctx, client, templateText, variables) string, error
    }

    class ChainResult {
        +Summary string
        +Category string
        +RoutingTeam string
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
    U ->> A: Step 1: Run --chain
    A ->> T: Step 2: Render summary prompt
    T -->> A: Step 3: Rendered prompt
    A ->> C: Step 4: Generate summary
    C ->> O: Step 5: LLM call 1
    O -->> C: Step 6: Summary
    C -->> A: Step 7: Summary response
    A ->> T: Step 8: Render classification prompt
    T -->> A: Step 9: Rendered prompt
    A ->> C: Step 10: Classify summary
    C ->> O: Step 11: LLM call 2
    O -->> C: Step 12: Category
    C -->> A: Step 13: Category response
    A ->> T: Step 14: Render routing prompt
    T -->> A: Step 15: Rendered prompt
    A ->> C: Step 16: Recommend department
    C ->> O: Step 17: LLM call 3
    O -->> C: Step 18: Department
    C -->> A: Step 19: Department response
    A -->> U: Step 20: Consolidated chain result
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
    │   └── prompt_chain_test.go
    ├── llm/
    │   ├── client.go
    │   ├── ollama.go
    │   └── ollama_test.go
    └── prompt/
        ├── template_engine.go
        ├── template_engine_test.go
        ├── complaint_template.go
        ├── strategies.go
        ├── strategies_test.go
        ├── engineering.go
        ├── engineering_test.go
        ├── chain.go
        └── chain_test.go
```

## Design Patterns and Principles

| Pattern or Principle   | Project Implementation                     | Benefit                  |
|------------------------|--------------------------------------------|--------------------------|
| Pipeline               | Sequential prompt chain                    | Task decomposition       |
| Compositional Design   | Reusable prompt components                 | Flexible construction    |
| Strategy Selection     | Runtime prompting modes                    | Behavior selection       |
| Adapter                | OllamaClient                               | Provider abstraction     |
| Dependency Injection   | Client passed into application functions   | Loose coupling           |
| Dependency Inversion   | Application depends on llm.Client          | Provider independence    |
| DTO                    | ChainResult, Request and Response          | Structured data transfer |
| Single Responsibility  | Focused application and template functions | Maintainability          |
| Separation of Concerns | app, llm and prompt packages               | Clear responsibilities   |
| Encapsulation          | Private client fields and helper functions | Controlled access        |
| DRY                    | Shared templates and generateChainStep     | Reduced duplication      |
| Fail-Fast              | Stop chain on failure                      | Avoid unnecessary work   |
| KISS                   | Native Go libraries and fixed workflow     | Reduced complexity       |
| Open/Closed Principle  | Provider abstraction                       | Extensibility            |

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

Each stage has a focused responsibility.

Intermediate outputs are passed explicitly to
subsequent stages.

### Compositional Design

Complex prompts are constructed using smaller
reusable components.

```go
const ClassificationTemplate = roleComponent +
classificationInstruction +
instructionComponent + `

Complaint summary: {{.Summary}}

Category:
`
```

Benefits include reusability, maintainability and
reduced duplication.

This demonstrates composition as a design principle,
not the GoF Composite structural design pattern.

### Strategy Selection

Prompting behaviors are selected at runtime.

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

The application does not need to manage
provider-specific HTTP requests.

### Dependency Injection

The LLM client is supplied externally.

```go
func ExecutePromptChain(
ctx context.Context,
client llm.Client,
complaint string,
) (ChainResult, error)
```

This permits real and mock LLM clients without
changing the application workflow.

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

    Application ..> Client: depends on
    Client <|.. OllamaClient
    Client <|.. MockClient
```

### Data Transfer Object Pattern

Request and response structs transfer data between
application and LLM integration layers.

ChainResult consolidates the outputs from multiple
LLM calls.

```go
type ChainResult struct {
Summary     string
Category    string
RoutingTeam string
}
```

### Single Responsibility Principle

Each component has one focused responsibility.

- Application: Coordinates workflows.
- TemplateEngine: Renders templates.
- BuildPrompt: Constructs shot-based prompts.
- BuildEngineeredPrompt: Constructs engineered prompts.
- ExecutePromptChain: Orchestrates sequential LLM stages.
- generateChainStep: Renders and executes one chain stage.
- OllamaClient: Communicates with Ollama.

### Separation of Concerns

The application separates responsibilities into packages.

- app: Application workflows and orchestration.
- llm: LLM integration and data models.
- prompt: Prompt construction and rendering.

### Encapsulation

Internal client configuration uses unexported fields.

```go
type OllamaClient struct {
baseURL    string
model      string
httpClient *http.Client
}
```

The generateChainStep function is also unexported.

### DRY — Don't Repeat Yourself

Shared prompt components and execution logic
are defined once and reused.

The generateChainStep function provides common
template rendering, request creation and inference
execution for all three chain stages.

### Fail-Fast Principle

The chain stops immediately when a stage fails.

```go
if err != nil {
return ChainResult{}, err
}
```

Subsequent LLM calls are not executed after a failure.

### KISS — Keep It Simple

The project uses native Go libraries, small functions
and a fixed sequential workflow.

Additional orchestration frameworks are not required.

### Open/Closed Principle

Additional LLM providers can implement the Client
interface without modifying application workflows.

The current prompt modes and fixed chain stages still
require code modification when their behavior changes.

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

Actual model responses may vary.

## Run Unit Tests

```bash
go test ./... -v
```

Expected total: 32 unit tests.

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

- Multiple sequential LLM calls increase latency and token usage.
- Incorrect intermediate responses can affect subsequent stages.
- Automated output validation is not implemented.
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
| V1.5    | Prompt Composition and Chaining             | In Progress |
| V1.6    | Structured JSON Output                      | Pending     |
| V1.7    | Schema and Go Struct Validation             | Pending     |
| V1.8    | Output Repair and Retry                     | Pending     |
| V1.9    | Prompt Registry and Versioning              | Pending     |
| V1.10   | Prompt Security and Guardrails              | Pending     |
| V1.11   | Prompt Evaluation and Benchmarking          | Pending     |
| V2.0    | REST API and Integrated UI                  | Pending     |

## Disclaimer

This project is developed exclusively for educational
and learning purposes.

It is not intended for commercial use or production
deployment.

The implementation is a proof of concept designed to
demonstrate AI concepts, software architecture,
design patterns and engineering practices.

All business data used in this project is synthetic.
