
# Prompt and Structured Output Engineering Platform

A native Golang implementation of a prompt engineering
and structured output platform for learning enterprise
Generative AI engineering concepts.

The project incrementally implements prompting strategies,
structured output generation, validation, prompt versioning,
security guardrails and evaluation.

## Project Information

| Property | Value |
|---|---|
| Project ID | P017 |
| Current milestone | V1.1 |
| Application version | 1.1.0 |
| Language | Golang |
| IDE | VS Code |
| Dependency management | Go Modules |
| Testing | Native Go testing |
| Environment | macOS ARM64 |
| LLM runtime | Ollama |
| Model | llama3.2:3b |
| Repository | prompt-structured-output-engine |

## Learning Objectives

- Native Golang application development
- LLM integration
- HTTP and JSON communication
- Prompt engineering
- Generation parameter configuration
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
- Temperature configuration
- Top-K configuration
- Top-P configuration
- Maximum generated token configuration
- HTTP timeout
- Context cancellation
- Error handling
- Mock HTTP server testing
- Command-line LLM demonstration

Status: Implementation provided; verification pending.

## High-Level Architecture

```mermaid
flowchart TD
    A["Step 1: User / Terminal"]
    B["Step 2: Golang Application"]
    C["Step 3: LLM Client Interface"]
    D["Step 4: Ollama Client"]
    E["Step 5: JSON Request + Generation Options"]
    F["Step 6: Native HTTP Client"]
    G["Step 7: Ollama REST API"]
    H["Step 8: llama3.2:3b"]
    I["Step 9: JSON Response"]
    J["Step 10: Response Decoding"]
    K["Step 11: Console Output"]

    A --> B --> C --> D --> E --> F --> G --> H
    H --> I --> J --> K

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C,D,E,F,G,H,J tech
```

## Low-Level Design

| Component | Responsibility |
|---|---|
| main | Application startup and dependency creation |
| internal/app | Application logic |
| Client | LLM provider abstraction |
| GenerationOptions | Generation parameter configuration |
| Request | Provider-independent generation input |
| Response | Provider-independent generation output |
| OllamaClient | Ollama API adapter |
| ollamaRequest | Ollama request DTO |
| ollamaResponse | Ollama response DTO |
| http.Client | HTTP communication |

## UML Class Diagram

Go interfaces, structs and packages are represented
using UML stereotypes.

```mermaid
classDiagram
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

    class App {
        <<package>>
        +Name() string
        +Version() string
        +Run()
        +RunLLM(ctx, client) error
    }

    class Main {
        <<package>>
        +main()
    }

    Client <|.. OllamaClient
    Request *-- GenerationOptions
    ollamaRequest *-- GenerationOptions
    Client ..> Request
    Client ..> Response
    OllamaClient ..> ollamaRequest
    OllamaClient ..> ollamaResponse
    App ..> Client
    Main ..> OllamaClient
    Main ..> App
```

## UML Sequence Diagram

```mermaid
sequenceDiagram
    actor User
    participant Main
    participant App
    participant Client as OllamaClient
    participant HTTP as Go HTTP Client
    participant Ollama
    participant Model as llama3.2:3b

    User->>Main: Step 1: go run . --llm
    Main->>Client: Step 2: Create client
    Main->>App: Step 3: RunLLM(ctx, client)
    App->>App: Step 4: Prepare request
    App->>Client: Step 5: Generate
    Client->>Client: Step 6: Serialize JSON
    Client->>HTTP: Step 7: POST /api/generate
    HTTP->>Ollama: Step 8: Send request

    alt Step 9A: Successful request
        Ollama->>Model: Step 9A.1: Inference
        Model-->>Ollama: Step 9A.2: Generated text
        Ollama-->>HTTP: Step 9A.3: HTTP 200 + JSON
        HTTP-->>Client: Step 9A.4: Response
        Client->>Client: Step 9A.5: Decode JSON
        Client-->>App: Step 10A: Response
        App-->>User: Step 11A: Display text
    else Step 9B: Request failure
        HTTP-->>Client: Step 9B.1: Error or non-200 response
        Client-->>App: Step 10B: Return error
        App-->>Main: Step 11B: Propagate error
        Main-->>User: Step 12B: Display error
    end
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
    └── llm/
        ├── client.go
        ├── ollama.go
        └── ollama_test.go
```

## Prerequisites

- Golang
- Git
- VS Code
- Official Go extension
- Ollama
- llama3.2:3b

## Environment Setup

Install Go on macOS:

```bash
brew install go
```

Alternatively, download the macOS ARM64 installer:

https://go.dev/dl/

Verify installation:

```bash
go version
go env GOROOT GOPATH GOOS GOARCH
```

Install VS Code:

```bash
brew install --cask visual-studio-code
```

Install the official Go extension:

```bash
code --install-extension golang.go
```

Install Go development tools using the VS Code
Go: Install/Update Tools command.

## Project Initialization

For a new project only:

```bash
mkdir -p ~/workspace/ai-engineering/golang/prompt-structured-output-engine

cd ~/workspace/ai-engineering/golang/prompt-structured-output-engine

go mod init github.com/bhawani021/prompt-structured-output-engine

mkdir -p internal/app internal/llm

git init
```

Existing repositories do not need to repeat initialization.

## Ollama Setup

Download Ollama if required:

https://ollama.com/download

Verify Ollama:

```bash
ollama --version
ollama list
```

Download the model if required:

```bash
ollama pull llama3.2:3b
```

Start Ollama if it is not already running:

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
  "prompt": "What is a duplicate credit card transaction?",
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

| Parameter | Value | Purpose |
|---|---|---|
| Temperature | 0.2 | Control randomness |
| Top-K | 40 | Restrict candidate tokens |
| Top-P | 0.9 | Cumulative probability threshold |
| Num Predict | 150 | Maximum generated tokens |
| Stream | false | Return complete response |

Low temperature can reduce randomness but does not
guarantee factual accuracy or deterministic output.

## Request Processing

```mermaid
flowchart TD
    A["Step 1: Request Struct"]
    B["Step 2: Ollama Request DTO"]
    C["Step 3: JSON Serialization"]
    D["Step 4: HTTP Request"]
    E["Step 5: Ollama Inference"]
    F["Step 6: JSON Deserialization"]
    G["Step 7: Response Struct"]

    A --> B --> C --> D --> E --> F --> G

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class A,B,C,D,E,F,G tech
```

## Format and Dependencies

```bash
go fmt ./...
go mod tidy
```

No external Go dependencies are required.

## Run Application

```bash
go run .
```

## Run LLM Demonstration

```bash
go run . --llm
```

Illustrative output:

```text
Prompt and Structured Output Engineering Platform
Version: 1.1.0
Go Version: go1.x.x
Operating System: darwin
Architecture: arm64
Status: Initialized

Prompt: What is a duplicate credit card transaction?
Response: A duplicate credit card transaction occurs
when the same purchase is charged more than once.
```

The actual generated response may vary.

## Unit Tests

```bash
go test -v ./...
```

| Test | Purpose |
|---|---|
| TestName | Verify application name |
| TestVersion | Verify application version |
| TestRun | Verify startup without panic |
| TestGenerateSuccess | Verify HTTP request and response |
| TestGenerateHTTPError | Verify non-200 response handling |
| TestGenerateInvalidJSON | Verify JSON decoding failure |
| TestGenerateCancelledContext | Verify request cancellation |

Total expected tests: 7.

The tests use httptest.Server and do not require a
running Ollama instance.

## Unit Test Architecture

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

V1.1 implements basic LLM communication only.
Structured complaint analysis is not yet implemented.

The platform will not execute actual financial actions.

## Design Patterns and Principles

### 1. Single Responsibility Principle (SRP)

Introduced in V1.0 and extended in V1.1.

Each package has a focused responsibility.

| Component | Responsibility |
|---|---|
| main | Application startup |
| app | Application logic |
| llm | LLM communication |
| Test files | Verification |

Code example:

```go
func main() {
    app.Run()
}
```

```mermaid
flowchart TD
    A["Step 1: Application"]
    B["Step 2.1: Startup"]
    C["Step 2.2: Application Logic"]
    D["Step 2.3: LLM Integration"]
    E["Step 2.4: Testing"]

    A --> B & C & D & E

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C,D,E tech
```

Benefits:

- Focused responsibilities
- Maintainability
- Independent testing

### 2. Separation of Concerns (SoC)

Introduced in V1.0.

Application startup, business logic, provider integration,
testing and module configuration are separated.

```go
import "testing"
```

The testing dependency is isolated in test files.

```mermaid
flowchart TD
    A["Step 1: Go Project"]
    B["Step 2.1: main.go"]
    C["Step 2.2: internal/app"]
    D["Step 2.3: internal/llm"]
    E["Step 2.4: Test Files"]
    F["Step 2.5: go.mod"]

    A --> B & C & D & E & F

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C,D,E,F tech
```

Benefits:

- Independent development
- Organized implementation
- Reduced coupling

### 3. Encapsulation

Introduced in V1.0.

Internal packages restrict imports from outside the
permitted parent directory tree.

Unexported fields and structs hide provider details.

```go
type OllamaClient struct {
    baseURL    string
    model      string
    httpClient *http.Client
}
```

```mermaid
flowchart TD
    A["Step 1: External Package"]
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

Use native Go libraries and implement only the current
milestone requirements.

```go
func Version() string {
    return "1.1.0"
}
```

```mermaid
flowchart TD
    A["Step 1: Requirement"]
    B{"Step 2: Required Now?"}
    C["Step 3A: Implement"]
    D["Step 3B: Defer"]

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

Introduced in V1.1.

The LLM dependency is supplied through a function parameter.

```go
func RunLLM(ctx context.Context, client llm.Client) error
```

```mermaid
flowchart TD
    A["Step 1: main.go"]
    B["Step 2: Create OllamaClient"]
    C["Step 3: Inject Client"]
    D["Step 4: Execute RunLLM"]

    A --> B --> C --> D

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C,D tech
```

Benefits:

- External dependency configuration
- Replaceable implementations
- Improved testability

### 7. Dependency Inversion Principle (DIP)

Introduced in V1.1.

Application logic depends on the Client interface
instead of the concrete OllamaClient.

```go
response, err := client.Generate(ctx, request)
```

```mermaid
flowchart TD
    A["Step 1: Application"]
    B["Step 2: Client Abstraction"]
    C["Step 3: Ollama Implementation"]

    A -->|Depends on| B
    C -->|Implements| B

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C tech
```

Benefits:

- Reduced coupling
- Provider-independent application logic
- Extensibility

### 8. Data Transfer Object (DTO)

Introduced in V1.1.

Structs represent generation inputs, outputs and
provider-specific API payloads.

```go
type Request struct {
    Prompt  string
    Options GenerationOptions
}
```

```mermaid
flowchart LR
    A["Step 1: Request DTO"]
    B["Step 2: Ollama DTO"]
    C["Step 3: JSON"]
    D["Step 4: Ollama API"]

    A --> B --> C --> D

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class A,B,C,D tech
```

Benefits:

- Explicit data contracts
- Type safety
- Separation of internal and external representations

### 9. Open/Closed Principle (OCP)

Introduced in V1.1.

The Client interface establishes an extension point
for additional LLM providers.

```mermaid
flowchart TD
    A["Step 1: Application"]
    B["Step 2: Client Interface"]
    C["Step 3A: OllamaClient - Implemented"]
    D["Step 3B: Other Providers - Future"]

    A --> B
    B --> C & D

    classDef tech fill:#fff3e0,stroke:#f57c00,color:#9a3412
    class B,C tech
    classDef planned stroke-dasharray:5 5
    class D planned
```

Benefits:

- Provider extensibility
- Reduced changes to application logic
- Improved maintainability

Additional providers are not implemented in V1.1.

## Design Pattern Differences

| Pattern / Principle | Primary Focus |
|---|---|
| SRP | Focused responsibility |
| SoC | Separation of concerns |
| Encapsulation | Controlled access |
| KISS | Reduced complexity |
| Adapter | Interface translation |
| DI | External dependency supply |
| DIP | Depend on abstractions |
| DTO | Structured data transfer |
| OCP | Extension without unnecessary modification |

## Project Roadmap

| Version | Milestone | Status |
|---|---|---|
| V1.0 | Golang Installation and Project Foundation | Completed |
| V1.1 | Ollama LLM Client and Generation Parameters | In progress |
| V1.2 | Prompt Templates and Variable Injection | Pending |
| V1.3 | Zero-Shot, One-Shot and Few-Shot Prompting | Pending |
| V1.4 | Role, Instruction and Context Engineering | Pending |
| V1.5 | Prompt Composition and Chaining | Pending |
| V1.6 | Structured JSON Output Generation | Pending |
| V1.7 | JSON Schema and Go Struct Validation | Pending |
| V1.8 | Automatic Output Repair and Retry | Pending |
| V1.9 | Prompt Registry and Version Management | Pending |
| V1.10 | Prompt Security and Guardrails | Pending |
| V1.11 | Prompt Evaluation and Benchmarking | Pending |
| V2.0 | REST API and Integrated UI | Pending |

## Current Limitations

- Ollama is the only implemented provider.
- Only non-streaming generation is supported.
- Model and server URL are configured in main.go.
- No automatic retries.
- No generation parameter validation.
- No explicit empty-response validation.
- No detailed provider error-body parsing.
- No response token metrics.
- No prompt templates.
- No structured LLM output validation.
- No prompt registry or guardrails.
- No evaluation framework.
- No REST API or UI.
- Application version is manually maintained.
- Application smoke test does not validate console output.
- Live model inference requires local verification.

## Disclaimer

This project is developed exclusively for educational
and learning purposes.

It is not intended for commercial use or production
deployment.

The implementation is a proof of concept (POC) designed
to demonstrate technical concepts, architecture,
design patterns, and engineering practices.

All business data used in this project is synthetic.
