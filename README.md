# Prompt and Structured Output Engineering Platform

A native Golang implementation of a prompt engineering
and structured output platform for learning enterprise
Generative AI engineering concepts.

The project incrementally implements prompting strategies,
structured output generation, validation, prompt versioning,
security guardrails and evaluation.

## Project Information

| Property              | Value                           |
|-----------------------|---------------------------------|
| Project ID            | P017                            |
| Current milestone     | V1.2                            |
| Application version   | 1.2.0                           |
| Language              | Golang                          |
| IDE                   | GoLand                          |
| Dependency management | Go Modules                      |
| Testing               | Native Go testing               |
| Environment           | macOS ARM64                     |
| LLM runtime           | Ollama                          |
| Model                 | llama3.2:3b                     |
| Repository            | prompt-structured-output-engine |

## Learning Objectives

- Native Golang application development
- LLM integration
- HTTP and JSON communication
- Generation parameter configuration
- Prompt templates and variable injection
- Prompt engineering strategies
- Structured output and validation
- Design patterns and architecture
- LLM evaluation and benchmarking

## Implemented Capabilities

### V1.0 — Golang Project Foundation

- Go installation and environment configuration
- Go Modules
- Application entry point
- Internal application package
- Application metadata
- Native unit testing
- Executable binary generation
- Git exclusions

Status: Completed and locally verified.

### V1.1 — Ollama LLM Client

- Provider-independent LLM interface
- Ollama HTTP client
- Request and response structs
- JSON serialization and deserialization
- Temperature, Top-K and Top-P configuration
- Maximum generated token configuration
- HTTP timeout
- Context cancellation
- Error handling
- Mock HTTP server testing
- Static prompt demonstration

Status: Completed and locally verified.

### V1.2 — Prompt Templates and Variable Injection

- Native Go text/template integration
- Reusable prompt template engine
- Dynamic variable substitution
- Multiline prompt templates
- Missing-key validation
- Template parsing error handling
- In-memory output buffering
- Banking complaint prompt template
- Dynamic prompt demonstration
- Fake LLM client testing
- Command-line execution mode selection

Status: Implementation provided; verification pending.

## High-Level Architecture

```mermaid
flowchart TD
    A["Step 1: User / Terminal"]
    B["Step 2: Golang Application"]
    C["Step 3.1: Prompt Template"]
    D["Step 3.2: Input Variables"]
    E["Step 4: Prompt Template Engine"]
    F["Step 5: Generated Prompt"]
    G["Step 6: LLM Client Interface"]
    H["Step 7: Ollama Client"]
    I["Step 8: Ollama REST API"]
    J["Step 9: llama3.2:3b"]
    K["Step 10: Generated Response"]
    L["Step 11: Console Output"]
    A --> B
    B --> C & D
    C & D --> E
    E --> F --> G --> H --> I --> J --> K --> L
    classDef tech fill: #fff3e0, stroke: #f57c00, color: #9a3412
    class B, E, G, H, I, J tech
```

## Low-Level Design

| Component         | Responsibility                       |
|-------------------|--------------------------------------|
| main              | Startup and execution mode selection |
| internal/app      | Application orchestration            |
| TemplateEngine    | Parse and render templates           |
| ComplaintTemplate | Reusable complaint instructions      |
| Client            | LLM provider abstraction             |
| GenerationOptions | Generation configuration             |
| Request           | LLM generation input                 |
| Response          | LLM generation output                |
| OllamaClient      | Ollama API adapter                   |
| ollamaRequest     | Ollama request DTO                   |
| ollamaResponse    | Ollama response DTO                  |
| http.Client       | HTTP communication                   |
| text/template     | Native template processing           |
| bytes.Buffer      | Collect rendered prompt text         |

## UML Class Diagram

Go structs, interfaces and packages are represented
using UML stereotypes.

```mermaid
classDiagram
    class TemplateEngine {
        <<struct>>
        +Render(templateText, variables) string, error
    }

    class PromptPackage {
        <<package>>
        +ComplaintTemplate string
        +NewTemplateEngine() *TemplateEngine
    }

    class App {
        <<package>>
        +Name() string
        +Version() string
        +Run()
        +RunLLM(ctx, client) error
        +RunPromptTemplate(ctx, client) error
    }

    class Client {
        <<interface>>
        +Generate(ctx, request) Response, error
    }

    class GenerationOptions {
        <<struct>>
        +float64 Temperature
        +int TopK
        +float64 TopP
        +int NumPredict
    }

    class Request {
        <<struct>>
        +string Prompt
        +GenerationOptions Options
    }

    class Response {
        <<struct>>
        +string Text
    }

    class OllamaClient {
        <<struct>>
        -string baseURL
        -string model
        -http.Client httpClient
        +Generate(ctx, request) Response, error
    }

    class ollamaRequest {
        <<struct>>
        +string Model
        +string Prompt
        +bool Stream
        +GenerationOptions Options
    }

    class ollamaResponse {
        <<struct>>
        +string Response
    }

    class Main {
        <<package>>
        +main()
    }

    PromptPackage ..> TemplateEngine
    App ..> PromptPackage
    App ..> TemplateEngine
    App ..> Client
    Client <|.. OllamaClient
    Client ..> Request
    Client ..> Response
    Request *-- GenerationOptions
    ollamaRequest *-- GenerationOptions
    OllamaClient ..> ollamaRequest
    OllamaClient ..> ollamaResponse
    Main ..> App
    Main ..> OllamaClient
```

## UML Sequence Diagram

```mermaid
sequenceDiagram
    actor User
    participant Main
    participant App
    participant Engine as TemplateEngine
    participant Template as text/template
    participant Buffer as bytes.Buffer
    participant Client as OllamaClient
    participant Ollama
    User ->> Main: Step 1: go run . --template
    Main ->> Client: Step 2: Create client
    Main ->> App: Step 3: RunPromptTemplate
    App ->> Engine: Step 4: Render
    Engine ->> Template: Step 5: Parse

    alt Step 6A: Valid template
        Template -->> Engine: Step 6A.1: Parsed template
        Engine ->> Template: Step 7: Execute
        alt Step 8A: Valid variables
            Template ->> Buffer: Step 8A.1: Write output
            Template -->> Engine: Step 8A.2: Success
            Engine ->> Buffer: Step 9: String()
            Buffer -->> Engine: Step 10: Prompt text
            Engine -->> App: Step 11: Generated prompt
            App ->> Client: Step 12: Generate
            Client ->> Ollama: Step 13: HTTP request
            Ollama -->> Client: Step 14: JSON response
            Client -->> App: Step 15: Response
            App -->> User: Step 16: Display output
        else Step 8B: Missing variable
            Template -->> Engine: Step 8B.1: Error
            Engine -->> App: Step 8B.2: Return error
            App -->> Main: Step 8B.3: Propagate error
            Main -->> User: Step 8B.4: Display error
        end
    else Step 6B: Invalid template
        Template -->> Engine: Step 6B.1: Parsing error
        Engine -->> App: Step 6B.2: Return error
        App -->> Main: Step 6B.3: Propagate error
        Main -->> User: Step 6B.4: Display error
    end
```

## Template Processing Flow

```mermaid
flowchart TD
    A["Step 1: Template Text"]
    B["Step 2: Parse Template"]
    C{"Step 3: Valid Syntax?"}
    D["Step 4A: Execute with Variables"]
    E["Step 4B: Return Parsing Error"]
    F{"Step 5: Execution Successful?"}
    G["Step 6A: Convert Buffer to String"]
    H["Step 6B: Return Execution Error"]
    I["Step 7: Return Generated Prompt"]
    A --> B --> C
    C -->|Yes| D --> F
    C -->|No| E
    F -->|Yes| G --> I
    F -->|No| H
    classDef tech fill: #fff3e0, stroke: #f57c00, color: #9a3412
    class B, D, G tech
```

## LLM Request Processing

```mermaid
flowchart TD
    A["Step 1: Generated Prompt"]
    B["Step 2: Request Struct"]
    C["Step 3: Ollama Request DTO"]
    D["Step 4: JSON Serialization"]
    E["Step 5: HTTP Request"]
    F["Step 6: Ollama Inference"]
    G["Step 7: JSON Deserialization"]
    H["Step 8: Response Struct"]
    A --> B --> C --> D --> E --> F --> G --> H
    classDef tech fill: #fff3e0, stroke: #f57c00, color: #9a3412
    class B, C, D, E, F, G, H tech
```

## Project Structure

```text
prompt-structured-output-engine/
├── go.mod
├── main.go
├── README.md
├── .gitignore
└── internal/
    ├── app/
    │   ├── app.go
    │   └── app_test.go
    ├── llm/
    │   ├── client.go
    │   ├── ollama.go
    │   └── ollama_test.go
    └── prompt/
        ├── template_engine.go
        ├── complaint_template.go
        └── template_engine_test.go
```

The llm filenames may differ if renamed locally.
Go package behavior is unchanged by these filenames.

## Prerequisites

- Golang
- Git
- GoLand
- Ollama
- llama3.2:3b

## Environment Setup

Install Go on macOS:

```bash
brew install go
```

Alternatively:

https://go.dev/dl/

Verify the Go environment:

```bash
go version
go env GOROOT GOPATH GOOS GOARCH
```

Install GoLand:

https://www.jetbrains.com/go/

Open the project directory in GoLand and configure
the installed Go SDK under the Go settings.

## Project Initialization

For a new repository only:

```bash
mkdir -p ~/workspace/ai-engineering/golang/prompt-structured-output-engine

cd ~/workspace/ai-engineering/golang/prompt-structured-output-engine

go mod init github.com/bhawani021/prompt-structured-output-engine

mkdir -p internal/app internal/llm internal/prompt

git init
```

Existing repositories do not need to repeat initialization.

## Ollama Setup

Download Ollama if required:

https://ollama.com/download

Verify installation:

```bash
ollama --version
ollama list
```

Download the model if required:

```bash
ollama pull llama3.2:3b
```

Start Ollama if not already running:

```bash
ollama serve
```

Verify the server:

```bash
curl http://localhost:11434/api/tags
```

## LLM API

Endpoint:

```text
POST http://localhost:11434/api/generate
```

Example request:

```json
{
  "model": "llama3.2:3b",
  "prompt": "Analyze a duplicate transaction complaint.",
  "stream": false,
  "options": {
    "temperature": 0.2,
    "top_k": 40,
    "top_p": 0.9,
    "num_predict": 150
  }
}
```

## Generation Parameters

| Parameter   | Project value | Purpose                           |
|-------------|---------------|-----------------------------------|
| Temperature | 0.2           | Control randomness                |
| Top-K       | 40            | Limit candidate token count       |
| Top-P       | 0.9           | Limit cumulative probability mass |
| Num Predict | 150           | Maximum generated tokens          |
| Stream      | false         | Return complete response          |

Low temperature reduces randomness but does not
guarantee correctness or deterministic output.

## Prompt Templates

Prompt templates separate reusable instructions from
request-specific input variables.

Example:

```text
Analyze the following banking complaint.

Customer: {{.CustomerName}}
Complaint: {{.Complaint}}

Provide a concise explanation of the complaint.
```

Input variables:

```go
variables := map[string]string{
"CustomerName": "John",
"Complaint": "My credit card was charged twice for INR 5,000.",
}
```

Generated prompt:

```text
Analyze the following banking complaint.

Customer: John
Complaint: My credit card was charged twice for INR 5,000.

Provide a concise explanation of the complaint.
```

## Template Syntax

| Syntax       | Purpose                       |
|--------------|-------------------------------|
| {{.Name}}    | Access a named input variable |
| {{.}}        | Access current template data  |
| {{if .Name}} | Conditional execution         |
| {{end}}      | End a control block           |

V1.2 demonstrates simple variable substitution.

## Template Engine

The native Go text/template package parses and
executes reusable templates.

```go
tmpl, err := template.New("prompt").
Option("missingkey=error").
Parse(templateText)
```

The missingkey option detects missing map keys.

Rendered output is collected in a bytes.Buffer.

```go
var buffer bytes.Buffer

err = tmpl.Execute(&buffer, variables)
```

The generated text is returned using:

```go
buffer.String()
```

Templates are parsed for each rendering operation.
Template caching is not implemented.

## Format and Dependencies

```bash
go fmt ./...
go mod tidy
```

No external Go dependencies are required.

## Application Execution

Display application metadata:

```bash
go run .
```

Execute static prompt demonstration:

```bash
go run . --llm
```

Execute dynamic prompt demonstration:

```bash
go run . --template
```

## GoLand Run Configuration

Create a Go Build configuration for the root package.

| Property          | Value                                                 |
|-------------------|-------------------------------------------------------|
| Name              | Prompt Template Demo                                  |
| Run kind          | Package                                               |
| Package path      | github.com/bhawani021/prompt-structured-output-engine |
| Working directory | Project root                                          |
| Program arguments | --template                                            |

## Illustrative Output

```text
Prompt and Structured Output Engineering Platform
Version: 1.2.0
Go Version: go1.x.x
Operating System: darwin
Architecture: arm64
Status: Initialized

Generated Prompt:
Analyze the following banking complaint.

Customer: John
Complaint: My credit card was charged twice for INR 5,000.

Provide a concise explanation of the complaint.

LLM Response:
The customer is reporting a possible duplicate
credit card transaction of INR 5,000.
```

The actual LLM response may vary.

## Unit Tests

Execute template engine tests:

```bash
go test -v ./internal/prompt
```

Execute all tests:

```bash
go test -v ./...
```

| Test                         | Purpose                              |
|------------------------------|--------------------------------------|
| TestName                     | Application name                     |
| TestVersion                  | Application version                  |
| TestRun                      | Application startup                  |
| TestGenerateSuccess          | HTTP request and response            |
| TestGenerateHTTPError        | Non-200 response handling            |
| TestGenerateInvalidJSON      | JSON decoding error                  |
| TestGenerateCancelledContext | Context cancellation                 |
| TestRenderSingleVariable     | Single variable substitution         |
| TestRenderMultipleVariables  | Multiple variable substitution       |
| TestRenderMissingVariable    | Missing variable detection           |
| TestRenderInvalidTemplate    | Invalid template syntax              |
| TestRenderStaticTemplate     | Template without variables           |
| TestRenderComplaintTemplate  | Banking complaint rendering          |
| TestRunPromptTemplate        | Application and template integration |

Total expected tests: 14.

Unit tests do not require a running Ollama instance.

## HTTP Mock Testing

```mermaid
sequenceDiagram
    actor Developer
    participant Test
    participant Client as OllamaClient
    participant Mock as httptest.Server

    Developer->>Test: Step 1: go test
    Test->>Mock: Step 2: Start mock server
    Test->>Client: Step 3: Inject mock URL
    Test->>Client: Step 4: Generate
    Client->>Mock: Step 5: HTTP request
    Mock->>Mock: Step 6: Validate request
    Mock-->>Client: Step 7: Simulated response
    Client-->>Test: Step 8: Decoded result
    Test->>Test: Step 9: Assert result
    Test->>Mock: Step 10: Close server
    Test-->>Developer: Step 11: Test summary
```

## Template Integration Testing

```mermaid
sequenceDiagram
    actor Developer
    participant Test
    participant App
    participant Engine as TemplateEngine
    participant Fake as fakeLLMClient

    Developer->>Test: Step 1: go test
    Test->>Fake: Step 2: Create fake client
    Test->>App: Step 3: RunPromptTemplate
    App->>Engine: Step 4: Render
    Engine-->>App: Step 5: Generated prompt
    App->>Fake: Step 6: Generate
    Fake->>Fake: Step 7: Capture request
    Fake-->>App: Step 8: Simulated response
    App-->>Test: Step 9: Return result
    Test->>Fake: Step 10: Inspect request
    Test-->>Developer: Step 11: Test result
```

## Test Coverage

```bash
go test -cover ./...
```

## Static Analysis

```bash
go vet ./...
```

## Build Executable

```bash
mkdir -p bin
go build -o bin/prompt-engine .
```

## Execute Binary

```bash
./bin/prompt-engine
./bin/prompt-engine --llm
./bin/prompt-engine --template
```

## Business Use Case

### Intelligent Banking Complaint Analysis

The planned platform will analyze synthetic banking
complaints and generate validated structured output.

Example input:

"My credit card was charged twice for an online
purchase of INR 5,000."

Planned structured output:

```json
{
  "complaintId": "CMP001",
  "category": "DUPLICATE_TRANSACTION",
  "sentiment": "NEGATIVE",
  "priority": "HIGH",
  "amount": 5000,
  "currency": "INR",
  "recommendedAction": "INVESTIGATE_TRANSACTION",
  "requiresHumanReview": true
}
```

V1.2 implements dynamic prompt construction and
plain-text LLM generation.

Structured complaint classification and output
validation are not yet implemented.

The platform will not execute actual financial actions.

## Design Patterns and Principles

### 1. Single Responsibility Principle (SRP)

Introduced in V1.0 and extended in V1.2.

Each component has a focused responsibility.

| Component  | Responsibility            |
|------------|---------------------------|
| main       | Application startup       |
| app        | Application orchestration |
| llm        | LLM communication         |
| prompt     | Prompt construction       |
| Test files | Verification              |

Code example:

```go
generatedPrompt, err := engine.Render(
    prompt.ComplaintTemplate,
    variables,
)
```

The template engine constructs the prompt without
performing LLM inference.

```mermaid
flowchart TD
    A["Step 1: Application"]
    B["Step 2.1: Startup"]
    C["Step 2.2: Application Logic"]
    D["Step 2.3: LLM Integration"]
    E["Step 2.4: Prompt Construction"]
    F["Step 2.5: Testing"]
    A --> B & C & D & E & F
    classDef tech fill: #fff3e0, stroke: #f57c00, color: #9a3412
    class B, C, D, E, F tech
```

Benefits:

- Focused responsibilities
- Maintainability
- Independent testing

### 2. Separation of Concerns (SoC)

Introduced in V1.0 and extended in V1.2.

Prompt instructions are separated from the
template processing implementation.

Code example:

```go
const ComplaintTemplate = `Customer: {{.CustomerName}}
Complaint: {{.Complaint}}`
```

This is an abbreviated example of the actual template.

```mermaid
flowchart TD
    A["Step 1: Prompt Package"]
    B["Step 2.1: template_engine.go"]
    C["Step 2.2: complaint_template.go"]
    D["Step 2.3: template_engine_test.go"]

    A --> B & C & D

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C,D tech
```

Benefits:

- Independent prompt maintenance
- Organized implementation
- Reduced coupling

### 3. Encapsulation

Introduced in V1.0.

Internal packages restrict imports from outside the
permitted parent directory tree.

Unexported fields hide provider-specific details.

```go
type OllamaClient struct {
    baseURL    string
    model      string
    httpClient *http.Client
}
```

```mermaid
flowchart TD
    A["Step 1: Calling Package"]
    B["Step 2: Exported Client API"]
    C["Step 3: Private Implementation"]

    A --> B --> C

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C tech
```

Benefits:

- Controlled access
- Implementation isolation
- Stable public contracts

### 4. Keep It Simple (KISS)

Introduced in V1.0.

Native Go libraries are used instead of external
prompt engineering frameworks.

```go
import (
    "bytes"
    "text/template"
)
```

```mermaid
flowchart TD
    A["Step 1: Prompt Rendering Requirement"]
    B{"Step 2: Native Library Available?"}
    C["Step 3A: Use Native Library"]
    D["Step 3B: Evaluate Alternatives"]

    A --> B
    B -->|Yes| C
    B -->|No| D

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class A,B,C tech
```

Benefits:

- Minimal dependencies
- Reduced complexity
- Faster learning

### 5. Adapter Pattern

Introduced in V1.1.

OllamaClient adapts the generic Client interface
to the Ollama REST API.

```go
type Client interface {
    Generate(ctx context.Context, request Request) (Response, error)
}
```

```mermaid
flowchart LR
    A["Step 1: Application"]
    B["Step 2: Client Interface"]
    C["Step 3: Ollama Adapter"]
    D["Step 4: Ollama API"]

    A --> B --> C --> D

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C,D tech
```

Benefits:

- Provider abstraction
- Reusable application logic
- Easier provider integration

### 6. Dependency Injection

Introduced in V1.1 and extended in V1.2.

The LLM dependency is supplied through a function
parameter instead of being constructed internally.

```go
func RunPromptTemplate(
    ctx context.Context,
    client llm.Client,
) error
```

```mermaid
flowchart TD
    A["Step 1: Application Entry Point or Test"]
    B["Step 2A: OllamaClient"]
    C["Step 2B: fakeLLMClient"]
    D["Step 3: Inject Client"]
    E["Step 4: RunPromptTemplate"]

    A --> B & C
    B & C --> D --> E

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C,D,E tech
```

Benefits:

- Replaceable dependencies
- Improved testability
- No real LLM required for unit tests

### 7. Dependency Inversion Principle (DIP)

Introduced in V1.1.

Application logic depends on the Client abstraction
rather than the concrete OllamaClient.

```go
response, err := client.Generate(ctx, request)
```

```mermaid
flowchart TD
    A["Step 1: Application"]
    B["Step 2: Client Abstraction"]
    C["Step 3A: Ollama Implementation"]
    D["Step 3B: Fake Test Implementation"]

    A -->|Depends on| B
    C -->|Implements| B
    D -->|Implements| B

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C,D tech
```

Benefits:

- Reduced coupling
- Provider-independent application logic
- Extensibility

### 8. Data Transfer Object (DTO)

Introduced in V1.1.

Structs transfer generation inputs, outputs and
provider-specific API payloads.

```go
type Request struct {
    Prompt  string
    Options GenerationOptions
}
```

```mermaid
flowchart LR
    A["Step 1: Generated Prompt"]
    B["Step 2: Request DTO"]
    C["Step 3: Ollama DTO"]
    D["Step 4: JSON"]
    E["Step 5: Ollama API"]
    A --> B --> C --> D --> E
    classDef tech fill: #fff3e0, stroke: #f57c00, color: #9a3412
    class B, C, D, E tech
```

Benefits:

- Explicit data contracts
- Type safety
- Separation of internal and external representations

### 9. Open/Closed Principle (OCP)

Introduced in V1.1.

The Client interface establishes an extension point
for additional LLM providers.

The template engine can also render different
templates without modifying its implementation.

```mermaid
flowchart TD
    A["Step 1: Application"]
    B["Step 2: TemplateEngine"]
    C["Step 3A: Complaint Template - Implemented"]
    D["Step 3B: Payment Template - Future"]
    E["Step 3C: Other Templates - Future"]

    A --> B
    B --> C & D & E

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C tech
    classDef planned stroke-dasharray:5 5
    class D,E planned
```

Benefits:

- Template extensibility
- Reduced changes to processing logic
- Improved maintainability

Additional providers and business templates are
not implemented in V1.2.

### 10. Pipeline Pattern

Introduced in V1.2.

Prompt construction and LLM generation are executed
as sequential processing stages.

```go
generatedPrompt, err := engine.Render(
    prompt.ComplaintTemplate,
    variables,
)
```

After successful rendering, the generated prompt
is assigned to the LLM request.

```go
request := llm.Request{
    Prompt: generatedPrompt,
}
```

This is an abbreviated request example.

```mermaid
flowchart LR
    A["Step 1: Input Variables"]
    B["Step 2: Template Rendering"]
    C["Step 3: LLM Request"]
    D["Step 4: LLM Generation"]
    E["Step 5: Response"]

    A --> B --> C --> D --> E

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C,D tech
```

Benefits:

- Clear processing stages
- Independent component testing
- Foundation for future prompt chaining

This is a simple sequential pipeline.
A generalized pipeline framework is not implemented.

### 11. Fail-Fast Principle

Introduced in V1.2.

Invalid template syntax and missing map keys are
detected before invoking the LLM.

```go
tmpl, err := template.New("prompt").
    Option("missingkey=error").
    Parse(templateText)

if err != nil {
    return "", err
}
```

```mermaid
flowchart TD
    A["Step 1: Render Template"]
    B{"Step 2: Rendering Successful?"}
    C["Step 3A: Invoke LLM"]
    D["Step 3B: Return Error"]

    A --> B
    B -->|Yes| C
    B -->|No| D

    style C fill:#dcfce7,stroke:#16a34a,color:#166534
    style D fill:#fee2e2,stroke:#dc2626,color:#991b1b
```

Benefits:

- Early error detection
- Avoid unnecessary LLM requests
- Prevent partially rendered prompts from being sent

Missing-key validation does not validate empty
values or the semantic correctness of inputs.

### 12. Don't Repeat Yourself (DRY)

Introduced explicitly in V1.2.

Reusable templates centralize prompt instructions.

```go
generatedPrompt, err := engine.Render(
    prompt.ComplaintTemplate,
    variables,
)
```

```mermaid
flowchart TD
    A["Step 1: Reusable Complaint Template"]
    B["Step 2.1: Customer A Variables"]
    C["Step 2.2: Customer B Variables"]
    D["Step 2.3: Customer C Variables"]
    E["Step 3.1: Customer A Prompt"]
    F["Step 3.2: Customer B Prompt"]
    G["Step 3.3: Customer C Prompt"]

    A --> B & C & D
    B --> E
    C --> F
    D --> G

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class A,E,F,G tech
```

Benefits:

- Reusable prompt instructions
- Centralized maintenance
- Reduced prompt duplication

## Design Pattern Differences

| Pattern / Principle | Primary Focus                               |
|---------------------|---------------------------------------------|
| SRP                 | Focused responsibility                      |
| SoC                 | Separation of concerns                      |
| Encapsulation       | Controlled access                           |
| KISS                | Reduced complexity                          |
| Adapter             | Interface translation                       |
| DI                  | External dependency supply                  |
| DIP                 | Depend on abstractions                      |
| DTO                 | Structured data transfer                    |
| OCP                 | Extension without unnecessary modification  |
| Pipeline            | Sequential processing stages                |
| Fail-Fast           | Early error detection                       |
| DRY                 | Avoid duplicated knowledge and instructions |

Text templating is not the GoF Template Method
design pattern.

NewTemplateEngine is a constructor-style Go function,
not a GoF Factory Method implementation.

## Project Roadmap

| Version | Milestone                                   | Status      |
|---------|---------------------------------------------|-------------|
| V1.0    | Golang Installation and Project Foundation  | Completed   |
| V1.1    | Ollama LLM Client and Generation Parameters | Completed   |
| V1.2    | Prompt Templates and Variable Injection     | In progress |
| V1.3    | Zero-Shot, One-Shot and Few-Shot Prompting  | Pending     |
| V1.4    | Role, Instruction and Context Engineering   | Pending     |
| V1.5    | Prompt Composition and Chaining             | Pending     |
| V1.6    | Structured JSON Output Generation           | Pending     |
| V1.7    | JSON Schema and Go Struct Validation        | Pending     |
| V1.8    | Automatic Output Repair and Retry           | Pending     |
| V1.9    | Prompt Registry and Version Management      | Pending     |
| V1.10   | Prompt Security and Guardrails              | Pending     |
| V1.11   | Prompt Evaluation and Benchmarking          | Pending     |
| V2.0    | REST API and Integrated UI                  | Pending     |

## Current Limitations

- Ollama is the only implemented provider.
- Only non-streaming generation is supported.
- Model and server URL are configured in main.go.
- No automatic retries.
- No generation parameter validation.
- No explicit empty-response validation.
- No detailed provider error-body parsing.
- No response token metrics.
- Template variables are limited to string values.
- Templates are parsed on every rendering operation.
- No template caching.
- No template file loading or registry.
- No validation of empty variable values.
- No prompt injection protection.
- Templates are trusted application constants.
- No structured LLM output validation.
- No prompt chaining or evaluation framework.
- No REST API or UI.
- Application version is manually maintained.
- Application smoke test does not validate console output.
- V1.2 live model inference requires local verification.

## Disclaimer

This project is developed exclusively for educational
and learning purposes.

It is not intended for commercial use or production
deployment.

The implementation is a proof of concept (POC) designed
to demonstrate technical concepts, architecture,
design patterns, and engineering practices.

All business data used in this project is synthetic.
