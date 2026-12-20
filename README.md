# Prompt and Structured Output Engineering Platform

A native Golang implementation exploring prompt engineering,
prompt templates, in-context learning, context engineering,
structured LLM outputs, output validation and prompt evaluation
using Ollama.

## Business Problem

Enterprise applications integrating Large Language Models
require consistent, reusable and predictable prompts.

Poorly designed prompts can produce inconsistent responses,
incorrect classifications and unreliable downstream processing.

This project explores practical techniques for improving
programmatic interactions with LLMs.

## Project Information

| Property              | Value              |
|-----------------------|--------------------|
| Project ID            | P017               |
| Current milestone     | V1.4               |
| Application version   | 1.4.0              |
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
    A["Step 1: User"] --> B["Step 2: CLI Application"]
    B --> C["Direct LLM Generation"]
    B --> D["Prompt Templates"]
    B --> E["Shot-Based Prompting"]
    B --> F["Role, Instruction and Context Engineering"]
    E --> E1["Zero-Shot"]
    E --> E2["One-Shot"]
    E --> E3["Few-Shot"]
    F --> F1["Role-Based"]
    F --> F2["Instruction-Based"]
    F --> F3["Context-Based"]
    F --> F4["Combined"]
    D --> G["Step 3: Template Engine"]
    E1 --> G
    E2 --> G
    E3 --> G
    F1 --> G
    F2 --> G
    F3 --> G
    F4 --> G
    G --> H["Step 4: Rendered Prompt"]
    C --> I["Step 5: LLM Client Interface"]
    H --> I
    I --> J["Step 6: OllamaClient"]
    J --> K["Step 7: Go HTTP Client"]
    K --> L["Step 8: Ollama - llama3.2:3b"]
    L --> M["Step 9: Generated Response"]
    M --> N["Step 10: Display Result"]
    style G fill: #e3f2fd, stroke: #1976d2, color: #000
    style L fill: #fff3e0, stroke: #f57c00, color: #000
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

Status: Implementation provided; verification pending.

## LLM Generation Parameters

| Parameter   | Value | Purpose                                          |
|-------------|------:|--------------------------------------------------|
| Temperature |   0.2 | Controls sampling randomness                     |
| Top-K       |    40 | Restricts sampling to the K most probable tokens |
| Top-P       |   0.9 | Restricts sampling using cumulative probability  |
| Num Predict |   150 | Maximum generated tokens                         |

All prompting strategies use identical model settings
to support consistent experimentation.

## Business Use Case

Classify synthetic banking customer complaints.

| Category | Description                 |
|----------|-----------------------------|
| BILLING  | Incorrect charges and fees  |
| FRAUD    | Unauthorized transactions   |
| PAYMENTS | Payment and transfer issues |
| SERVICE  | Customer service issues     |

The application demonstrates how different prompting
techniques and additional contextual information can
influence LLM classifications.

Model responses are displayed for learning and
manual inspection.

Automated accuracy evaluation and output validation
are not implemented in the current milestone.

## Prompt Engineering Techniques

| Technique         | Description                                 |
|-------------------|---------------------------------------------|
| Zero-Shot         | Provides task instructions without examples |
| One-Shot          | Provides one labelled example               |
| Few-Shot          | Provides multiple labelled examples         |
| Role-Based        | Assigns a domain-specific role to the LLM   |
| Instruction-Based | Defines explicit rules and constraints      |
| Context-Based     | Provides relevant contextual information    |
| Combined          | Combines role, instructions and context     |

### Zero-Shot Prompting

Provides task instructions without labelled examples.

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

Provides additional information relevant to the task.

```text
Context:
The disputed charge is an annual card fee charged
by the bank, not a merchant purchase.
```

### Combined Prompting

Combines multiple prompt components into a single
prompt.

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

    style G fill:#e3f2fd,stroke:#1976d2,color:#000
```

### System Prompt and User Prompt

A system prompt establishes model behavior,
identity and constraints.

A user prompt provides the task or request.

The current implementation combines these components
within a single prompt rather than using separate
API-level system and user messages.

## Prompt Engineering Execution Flow

```mermaid
flowchart TD
    A["Step 1: Customer Complaint"]
    A --> B["Step 2: Select Engineering Mode"]
    B --> C["Role-Based"]
    B --> D["Instruction-Based"]
    B --> E["Context-Based"]
    B --> F["Combined"]
    C --> G["Step 3: Construct Prompt"]
    D --> G
    E --> G
    F --> G
    G --> H["Step 4: Render Template"]
    H --> I["Step 5: LLM Inference"]
    I --> J["Step 6: Display Result"]
```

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

    class TemplateEngine {
        +Render(templateText, variables) string, error
    }

    class Application {
        +RunPromptTemplate(ctx, client) error
        +RunPromptStrategies(ctx, client) error
        +RunPromptEngineering(ctx, client) error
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
    Application ..> TemplateEngine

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
    participant P as PromptEngineering
    participant T as TemplateEngine
    participant C as OllamaClient
    participant O as Ollama

    U->>A: Step 1: Run --engineering

    loop Each prompting mode

        A->>P: Step 2: BuildEngineeredPrompt
        P->>P: Step 3: Select prompt components
        P->>T: Step 4: Render template
        T-->>P: Step 5: Rendered prompt
        P-->>A: Step 6: Return prompt
        A->>C: Step 7: Generate request
        C->>O: Step 8: HTTP POST /api/generate
        O-->>C: Step 9: JSON response
        C-->>A: Step 10: Generated category
        A-->>U: Step 11: Display result

    end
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
    │   └── prompt_engineering_test.go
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
        └── engineering_test.go
```

## Design Patterns and Principles

| Pattern or Principle   | Project Implementation                   | Benefit                  |
|------------------------|------------------------------------------|--------------------------|
| Compositional Design   | Reusable prompt components               | Flexible construction    |
| Strategy Selection     | Prompting modes selected at runtime      | Behavior selection       |
| Adapter                | OllamaClient                             | Provider abstraction     |
| Dependency Injection   | Client passed into application functions | Loose coupling           |
| Dependency Inversion   | Application depends on llm.Client        | Provider independence    |
| DTO                    | Request and Response structs             | Structured data transfer |
| Single Responsibility  | Dedicated prompt engine                  | Focused responsibilities |
| Separation of Concerns | app, llm and prompt packages             | Maintainability          |
| Encapsulation          | Private OllamaClient fields              | Controlled access        |
| DRY                    | Shared instructions and examples         | Reduced duplication      |
| Fail-Fast              | Invalid mode and template validation     | Early error detection    |
| Pipeline               | Construct, render and execute            | Clear processing flow    |
| KISS                   | Native Go standard libraries             | Reduced complexity       |
| Open/Closed Principle  | Provider abstraction through interfaces  | Extensibility            |

### Compositional Design

Complex prompts are constructed from smaller reusable
components.

```go
case Combined:
templateText += roleComponent
templateText += instructionComponent
templateText += contextComponent
```

```mermaid
flowchart TD
    A["Step 1: Select Components"]
    A --> B["Role"]
    A --> C["Instructions"]
    A --> D["Context"]
    B --> E["Step 2: Compose Prompt"]
    C --> E
    D --> E
    E --> F["Step 3: Render Template"]
    F --> G["Step 4: LLM Inference"]
```

Benefits:

- Reusability
- Flexible prompt construction
- Maintainability
- Reduced duplication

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

Application code does not need to manage
provider-specific HTTP requests.

### Dependency Injection

The LLM client is supplied externally.

```go
func RunPromptEngineering(
ctx context.Context,
client llm.Client,
) error
```

This permits real and mock LLM clients without
changing application workflow logic.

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

### Data Transfer Object Pattern

Request and response structs transfer data between
the application and LLM integration layers.

```go
type Request struct {
    Prompt  string
    Options GenerationOptions
}

type Response struct {
    Text string
}
```

### Single Responsibility Principle

Each component has a focused responsibility.

- Application: Coordinates workflows.
- TemplateEngine: Renders templates.
- BuildPrompt: Constructs shot-based prompts.
- BuildEngineeredPrompt: Constructs role, instruction
  and context-based prompts.
- OllamaClient: Communicates with Ollama.

### Separation of Concerns

The application separates responsibilities into packages.

- app: Application workflows.
- llm: LLM integration and data models.
- prompt: Prompt construction and rendering.

### Encapsulation

Internal client configuration is maintained through
unexported struct fields.

```go
type OllamaClient struct {
baseURL    string
model      string
httpClient *http.Client
}
```

### DRY — Don't Repeat Yourself

Shared instructions, examples and prompt templates
are defined once and reused across prompting modes.

```go
templateText := classificationInstruction
```

### Fail-Fast Principle

Unsupported engineering modes return an error
before an LLM request is executed.

```go
default:
    return "", fmt.Errorf(
        "unsupported engineering mode: %s",
        mode,
    )
```

### Pipeline Pattern

The prompt workflow consists of sequential stages.

```mermaid
flowchart LR
    A["Step 1: Input"]
    B["Step 2: Construct Prompt"]
    C["Step 3: Render Template"]
    D["Step 4: LLM Inference"]
    E["Step 5: Output"]
    A --> B --> C --> D --> E
```

### KISS — Keep It Simple

Native Go libraries, small functions and minimal
abstractions are used to focus on AI learning.

### Open/Closed Principle

Additional LLM providers can implement the Client
interface without modifying application workflows.

Adding new prompting modes currently requires updating
the switch-based prompt selection logic.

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

Illustrative results:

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

Illustrative results:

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

The application also prints the complete rendered
prompt for each mode.

Actual model responses may vary.

## Run Unit Tests

```bash
go test ./... -v
```

Expected total: 27 unit tests.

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

## Project Roadmap

| Version | Milestone                                   | Status      |
|---------|---------------------------------------------|-------------|
| V1.0    | Golang Project Foundation                   | Completed   |
| V1.1    | Ollama LLM Client and Generation Parameters | Completed   |
| V1.2    | Prompt Templates and Variable Injection     | Completed   |
| V1.3    | Zero-Shot, One-Shot and Few-Shot Prompting  | Completed   |
| V1.4    | Role, Instruction and Context Engineering   | In Progress |
| V1.5    | Prompt Composition and Chaining             | Pending     |
| V1.6    | Structured JSON Output                      | Pending     |
| V1.7    | Schema and Go Struct Validation             | Pending     |
| V1.8    | Output Repair and Retry                     | Pending     |
| V1.9    | Prompt Registry and Versioning              | Pending     |
| V1.10   | Prompt Security                             | Pending     |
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
