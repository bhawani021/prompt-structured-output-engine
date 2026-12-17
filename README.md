# Prompt and Structured Output Engineering Platform

A native Golang implementation exploring prompt engineering,
prompt templates, in-context learning, structured LLM outputs,
output validation and prompt evaluation using Ollama.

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
| Current milestone     | V1.3               |
| Application version   | 1.3.0              |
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
    A["Step 1: User Input"] --> B["Step 2: CLI Application"]
    B --> C["LLM Generation"]
    B --> D["Prompt Template"]
    B --> E["Prompt Strategies"]
    E --> E1["Zero-Shot"]
    E --> E2["One-Shot"]
    E --> E3["Few-Shot"]
    E1 --> F["Step 3: Template Engine"]
    E2 --> F
    E3 --> F
    D --> F
    F --> G["Step 4: Rendered Prompt"]
    C --> H["Step 5: LLM Client Interface"]
    G --> H
    H --> I["Step 6: OllamaClient"]
    I --> J["Step 7: Go HTTP Client"]
    J --> K["Step 8: Ollama - llama3.2:3b"]
    K --> L["Step 9: Generated Response"]
    L --> M["Step 10: Display Result"]
    style F fill: #e3f2fd, stroke: #1976d2, color: #000
    style K fill: #fff3e0, stroke: #f57c00, color: #000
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
- Connection timeout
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
- Sequential execution of all three strategies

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

## Prompt Engineering Techniques

### Zero-Shot Prompting

Provides task instructions without labelled examples.

The model uses its existing knowledge to perform the task.

Example:

```text
Classify the customer complaint.

Categories: BILLING, FRAUD, PAYMENTS, SERVICE.

Complaint: Someone used my card without permission.

Category:
```

### One-Shot Prompting

Provides one labelled example before the actual input.

Example:

```text
Example 1:
Complaint: I was charged an incorrect annual fee.
Category: BILLING

Complaint: Someone used my card without permission.
Category:
```

### Few-Shot Prompting

Provides multiple labelled examples before the actual input.

Example:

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

The actual implementation also includes the shared
classification instructions and output constraints.

## In-Context Learning

In-context learning is the ability of an LLM to adapt
its responses based on instructions and examples
provided within its current input context.

It does not require retraining or updating model weights.

This project demonstrates in-context learning through
one-shot and few-shot prompting.

## Prompt Construction

```mermaid
flowchart TD
    A["Step 1: Shared Task Instruction"]
    B["Step 2: Select Prompting Strategy"]
    A --> B
    B --> C["Zero-Shot: No Examples"]
    B --> D["One-Shot: One Example"]
    B --> E["Few-Shot: Four Examples"]
    C --> F["Step 3: Append Complaint Template"]
    D --> F
    E --> F
    F --> G["Step 4: Inject Complaint Variable"]
    G --> H["Step 5: Render Final Prompt"]
    H --> I["Step 6: Send Prompt to LLM"]
    style H fill: #e3f2fd, stroke: #1976d2, color: #000
```

## Business Use Case

Classify synthetic banking customer complaints.

| Category | Description                 |
|----------|-----------------------------|
| BILLING  | Incorrect charges and fees  |
| FRAUD    | Unauthorized transactions   |
| PAYMENTS | Payment and transfer issues |
| SERVICE  | Customer service issues     |

The same synthetic complaint is processed using all
three prompting strategies.

Model responses are displayed for learning and manual
inspection. Automated accuracy evaluation and output
validation are not implemented in this milestone.

## UML Class Diagram

```mermaid
classDiagram
    class Client {
        <<interface>>
        +Generate(ctx Context, request Request) Response, error
    }

    class OllamaClient {
        -baseURL string
        -model string
        -httpClient HttpClient
        +Generate(ctx Context, request Request) Response, error
    }

    class TemplateEngine {
        +Render(templateText string, variables map) string, error
    }

    class Strategy {
        <<enumeration>>
        ZeroShot
        OneShot
        FewShot
    }

    class PromptStrategyModule {
<<packagefunctions>>
+BuildPrompt(strategy Strategy, complaint string) string, error
}

class Application {
<<packagefunctions>>
+RunPromptStrategies(ctx Context, client Client) error
}

Client <|.. OllamaClient
Application ..> Client
Application ..> PromptStrategyModule
PromptStrategyModule ..> Strategy
PromptStrategyModule ..> TemplateEngine
```

## UML Sequence Diagram

```mermaid
sequenceDiagram
    actor U as User
    participant A as Application
    participant S as Prompt Strategy
    participant T as TemplateEngine
    participant C as OllamaClient
    participant O as Ollama
    U ->> A: Step 1: Run --strategies

    loop Each prompting strategy
        A ->> S: Step 2: BuildPrompt
        S ->> S: Step 3: Select prompt components
        S ->> T: Step 4: Render template
        T -->> S: Step 5: Rendered prompt
        S -->> A: Step 6: Return prompt
        A ->> C: Step 7: Generate request
        C ->> O: Step 8: HTTP POST
        O -->> C: Step 9: JSON response
        C -->> A: Step 10: Generated category
        A -->> U: Step 11: Display result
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
    │   └── prompt_strategy_test.go
    ├── llm/
    │   ├── client.go
    │   ├── ollama.go
    │   └── ollama_test.go
    └── prompt/
        ├── template_engine.go
        ├── template_engine_test.go
        ├── complaint_template.go
        ├── strategies.go
        └── strategies_test.go
```

## Design Patterns and Principles

| Pattern or Principle   | Project Implementation                           | Benefit                                |
|------------------------|--------------------------------------------------|----------------------------------------|
| Strategy selection     | BuildPrompt selects prompt strategies            | Runtime behavior selection             |
| Adapter                | OllamaClient                                     | Isolates provider-specific integration |
| Dependency Injection   | LLM client passed into application functions     | Loose coupling                         |
| Dependency Inversion   | Application depends on llm.Client                | Provider independence                  |
| DTO                    | LLM request and response structs                 | Structured data transfer               |
| Single Responsibility  | Dedicated template engine                        | Focused responsibilities               |
| Separation of Concerns | app, llm and prompt packages                     | Maintainability                        |
| Encapsulation          | Private OllamaClient fields                      | Controlled access                      |
| DRY                    | Shared instructions and examples                 | Reduced duplication                    |
| Fail-Fast              | Invalid strategy and missing variable validation | Early error detection                  |
| Pipeline               | Construct, render and execute prompt             | Clear execution flow                   |
| KISS                   | Native Go libraries and simple logic             | Reduced complexity                     |
| Open/Closed Principle  | Provider abstraction through llm.Client          | Supports alternative LLM providers     |

### Strategy Selection

The application selects different prompting behaviors
at runtime.

```go
switch strategy {
case OneShot:
templateText += billingExample
case FewShot:
templateText += billingExample
templateText += fraudExample
templateText += paymentsExample
templateText += serviceExample
case ZeroShot:
// No examples.
}
```

This demonstrates strategy selection using conditional
logic rather than a full polymorphic GoF Strategy
Pattern implementation.

### Adapter Pattern

OllamaClient adapts the Ollama REST API to the
provider-independent Client interface.

```go
type Client interface {
Generate(
ctx context.Context,
request Request,
) (Response, error)
}
```

The application does not need to manage Ollama-specific
HTTP requests directly.

### Dependency Injection

The LLM client is supplied as a function parameter.

```go
func RunPromptStrategies(
ctx context.Context,
client llm.Client,
) error
```

This allows live Ollama inference and mock-based testing
without changing application logic.

### Dependency Inversion Principle

Application code depends on the Client interface
rather than directly depending on OllamaClient.

```mermaid
flowchart TD
    A["Application"]
    B["LLM Client Interface"]
    C["OllamaClient"]
    D["Mock Client"]
    A -->|Depends on| B
    C -.->|Implements| B
    D -.->|Implements| B
```

### Data Transfer Object Pattern

Request and response structs transfer data between
the application and the LLM integration layer.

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

- Application: Coordinates use cases.
- TemplateEngine: Renders prompt templates.
- BuildPrompt: Constructs prompts for a selected strategy.
- OllamaClient: Communicates with Ollama.

### Separation of Concerns

The application is organized into independent packages.

- app: Application workflows.
- llm: LLM communication and data models.
- prompt: Prompt construction and rendering.

### Encapsulation

OllamaClient maintains its internal configuration
using unexported fields.

```go
type OllamaClient struct {
baseURL    string
model      string
httpClient *http.Client
}
```

### DRY — Don't Repeat Yourself

Common task instructions and labelled examples
are defined once and reused.

```go
templateText := classificationInstruction
```

The billing example is shared between one-shot
and few-shot prompting.

### Fail-Fast Principle

Unsupported prompting strategies return an error
before an LLM request is executed.

```go
default:
return "", fmt.Errorf(
"unsupported strategy: %s",
strategy,
)
```

### Pipeline Pattern

The prompt execution workflow consists of sequential
processing stages.

```mermaid
flowchart LR
    A["Step 1: Input"]
    B["Step 2: Construct Prompt"]
    C["Step 3: Render"]
    D["Step 4: LLM Inference"]
    E["Step 5: Output"]
    A --> B --> C --> D --> E
```

### KISS — Keep It Simple

The project uses native Go libraries, small functions
and minimal abstractions to focus on learning.

### Open/Closed Principle

Additional LLM providers can implement the existing
Client interface without modifying application workflows.

The current switch-based prompt strategy selection
still requires modification when introducing a new strategy.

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

The application also displays the rendered prompt
for every strategy.

Actual model responses may vary.

## Run Unit Tests

```bash
go test ./... -v
```

Expected total: 20 unit tests.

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
| V1.3    | Zero-Shot, One-Shot and Few-Shot Prompting  | In Progress |
| V1.4    | Role, Instruction and Context Prompting     | Pending     |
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
