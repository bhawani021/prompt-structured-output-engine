# Prompt and Structured Output Engineering Platform

A native Golang implementation exploring prompt engineering,
context engineering, structured output, JSON Schema,
automatic output repair and prompt version management.

## Business Problem

Enterprise applications interacting programmatically with LLMs
require consistent, valid and maintainable responses.

Poorly designed prompts, invalid responses and uncontrolled
prompt changes can cause integration failures and incorrect
business decisions.

This project demonstrates fundamental AI engineering techniques
for addressing these challenges.

## Project Information

| Property            | Value              |
|---------------------|--------------------|
| Project ID          | P017               |
| Current milestone   | V1.9               |
| Application version | 1.9.0              |
| Language            | Golang             |
| IDE                 | GoLand             |
| LLM runtime         | Ollama             |
| Model               | llama3.2:3b        |
| Business domain     | Banking            |
| Testing             | Go testing package |

## Learning Objectives

- LLM inference and generation parameters
- Prompt templates and variable injection
- Zero-shot, one-shot and few-shot prompting
- In-context learning
- Role-based prompting
- Instruction-based prompting
- Context engineering
- Prompt composition and chaining
- Context propagation
- Structured JSON output
- JSON mode and JSON Schema
- Go struct deserialization
- Business rule validation
- Output guardrails
- Automatic output repair
- Bounded retries
- Prompt Registry
- Prompt version management
- Runtime prompt selection
- Prompt activation and rollback
- Basic prompt governance

## Technology Stack

- Golang
- GoLand
- Ollama
- llama3.2:3b
- net/http
- encoding/json
- text/template
- testing
- net/http/httptest
- Git

## Architecture

```mermaid
flowchart TD
    A["Step 1: User"] --> B["Step 2: CLI Application"]
    B --> C["Prompt Strategies"]
    B --> D["Prompt Engineering"]
    B --> E["Prompt Chaining"]
    B --> F["Structured Output"]
    B --> G["Prompt Registry"]
    C --> H["Step 3: Prompt Construction"]
    D --> H
    E --> H
    F --> H
    G --> H
    H --> I["Step 4: Template Engine"]
    I --> J["Step 5: LLM Client"]
    J --> K["Step 6: Ollama"]
    K --> L["Step 7: Generated Response"]
    L --> M["Text Response"]
    L --> N["Structured Output Validation"]
    N --> O["Valid Result"]
    N --> P["Invalid Result"]
    P --> Q["Optional Repair Workflow"]
    Q --> J
    style G fill: #e8f5e9, stroke: #388e3c, color: #000
    style K fill: #fff3e0, stroke: #f57c00, color: #000
```

The application provides independent demonstrations of each
AI engineering technique.

Automatic repair is available through the dedicated repair
workflow.

## Business Use Case

Classify synthetic banking complaints and recommend the
appropriate department.

| Category | Description                 | Department          |
|----------|-----------------------------|---------------------|
| BILLING  | Incorrect fees and charges  | Billing Operations  |
| FRAUD    | Unauthorized transactions   | Fraud Operations    |
| PAYMENTS | Payment and transfer issues | Payments Operations |
| SERVICE  | Customer service issues     | Customer Service    |

## Project Milestones

### V1.0 — Project Foundation

- Golang and GoLand configuration
- Go module initialization
- Application entry point
- Essential unit tests

Status: Completed and verified.

### V1.1 — Ollama LLM Client and Generation Parameters

- Provider-independent LLM Client interface
- Native Go HTTP client
- Ollama REST API integration
- JSON request and response processing
- LLM generation parameters

Status: Completed and verified.

### V1.2 — Prompt Templates and Variable Injection

- Reusable prompt templates
- Native text/template package
- Dynamic variable injection
- Missing variable validation

Status: Completed and verified.

### V1.3 — Zero-Shot, One-Shot and Few-Shot Prompting

- Zero-shot prompting
- One-shot prompting
- Few-shot prompting
- In-context learning
- Prompt strategy selection

Status: Completed and verified.

### V1.4 — Role, Instruction and Context Engineering

- Role-based prompting
- Instruction-based prompting
- Context-based prompting
- Combined prompting

Status: Completed and verified.

### V1.5 — Prompt Composition and Chaining

- Reusable prompt components
- Sequential prompt chaining
- Context propagation
- Complaint summarization
- Complaint classification
- Department recommendation

Status: Completed and verified.

### V1.6 — Structured JSON Output

- Structured output instructions
- Ollama JSON mode
- JSON deserialization
- Go struct mapping

Status: Completed and verified.

### V1.7 — JSON Schema and Go Struct Validation

- JSON Schema
- Schema-constrained generation
- Required field validation
- Category and department validation
- Deterministic business validation

Status: Completed and verified.

### V1.8 — Automatic Output Repair and Retry

- Invalid output detection
- Validation feedback
- Automatic repair prompts
- Iterative refinement
- Bounded retries

Status: Completed and verified.

### V1.9 — Prompt Registry and Version Management

- Prompt metadata
- Centralized in-memory Prompt Registry
- Multiple prompt versions
- Version retrieval
- Active version tracking
- Duplicate version prevention
- Runtime prompt selection
- Prompt activation and rollback

Status: In progress; verification pending.

## LLM Generation Parameters

| Parameter   | Value | Purpose                                |
|-------------|------:|----------------------------------------|
| Temperature |   0.2 | Controls sampling randomness           |
| Top-K       |    40 | Restricts candidate tokens             |
| Top-P       |   0.9 | Restricts cumulative token probability |
| Num Predict |   150 | Maximum generated tokens               |

Generation parameters influence model behavior but do not
guarantee correct or deterministic responses.

## Prompt Engineering Techniques

| Technique         | Description                              |
|-------------------|------------------------------------------|
| Zero-Shot         | Performs a task without examples         |
| One-Shot          | Provides one example                     |
| Few-Shot          | Provides multiple examples               |
| Role-Based        | Assigns a domain-specific role           |
| Instruction-Based | Provides explicit rules                  |
| Context-Based     | Provides relevant background information |
| Combined          | Combines role, instructions and context  |

### In-Context Learning

In-context learning enables a model to adapt its response
using examples and information supplied in its input context,
without updating model weights.

### Prompt Components

| Component     | Purpose                          |
|---------------|----------------------------------|
| Role          | Defines expected behavior        |
| Instruction   | Defines the task and constraints |
| Context       | Provides relevant information    |
| Examples      | Demonstrates expected behavior   |
| Input         | Supplies user data               |
| Output Format | Defines the response structure   |

The current project combines these components into a single
prompt rather than separate system and user message objects.

## Prompt Templates

Prompt templates separate reusable instructions from
dynamic input variables.

Example:

```text
Analyze the following banking complaint.

Customer: {{.CustomerName}}
Complaint: {{.Complaint}}
```

The application uses the native Go text/template package.

```mermaid
flowchart TD
    A["Step 1: Prompt Template"]
    B["Step 2: Input Variables"]
    A --> C["Step 3: Template Engine"]
    B --> C
    C --> D["Step 4: Rendered Prompt"]
    D --> E["Step 5: LLM"]
    E --> F["Step 6: Response"]
```

## Prompt Composition

Prompt composition combines reusable components such as
role, instructions, context and input into one prompt.

```mermaid
flowchart TD
    A["Role"] --> E["Step 1: Compose Prompt"]
    B["Instructions"] --> E
    C["Context"] --> E
    D["Complaint"] --> E
    E --> F["Step 2: Render Prompt"]
    F --> G["Step 3: LLM Inference"]
    G --> H["Step 4: Response"]
```

## Prompt Chaining

Prompt chaining divides a complex task into sequential
LLM requests.

```mermaid
flowchart TD
    A["Step 1: Customer Complaint"]
    A --> B["Step 2: Summarization"]
    B --> C["Step 3: Classification"]
    C --> D["Step 4: Department Recommendation"]
    B --> D
    D --> E["Step 5: Combined Result"]
```

### Context Propagation

Intermediate outputs are passed explicitly between
execution stages.

| Stage          | Input                | Output     |
|----------------|----------------------|------------|
| Summarization  | Customer complaint   | Summary    |
| Classification | Summary              | Category   |
| Routing        | Summary and category | Department |

The workflow is application-controlled rather than
an autonomous agent.

## Structured JSON Output

Structured output allows LLM responses to be consumed
programmatically.

Example:

```json
{
  "category": "FRAUD",
  "department": "Fraud Operations"
}
```

### Go Struct

```go
type ComplaintResult struct {
Category   string `json:"category"`
Department string `json:"department"`
}
```

### Structured Output Techniques

| Technique           | Purpose                                             |
|---------------------|-----------------------------------------------------|
| Prompt instructions | Request the expected output format                  |
| JSON mode           | Constrain output to JSON                            |
| JSON Schema         | Define structure and supported values               |
| Local validation    | Reject invalid structure and business relationships |

## JSON Schema and Business Validation

The complaint schema defines:

- JSON object type
- Required category and department fields
- String data types
- Supported category and department values
- No additional properties

The application also validates the category-to-department
relationship using deterministic Go logic.

Example of invalid business output:

```json
{
  "category": "FRAUD",
  "department": "Billing Operations"
}
```

The response is valid JSON but contains an invalid
business relationship.

```mermaid
flowchart TD
    A["Step 1: LLM Response"]
    A --> B{"Step 2: Valid JSON?"}
    B -- No --> F["Reject"]
    B -- Yes --> C{"Step 3: Valid Structure?"}
    C -- No --> F
    C -- Yes --> D{"Step 4: Valid Business Rules?"}
    D -- No --> F
    D -- Yes --> E["Step 5: Return ComplaintResult"]
```

## Automatic Output Repair

Invalid LLM responses are returned to the model along
with validation feedback.

The repair prompt includes:

- Original complaint
- Classification rules
- Previous invalid response
- Validation error
- Correction instructions

```mermaid
flowchart TD
    A["Step 1: Generate Response"]
    A --> B{"Step 2: Validate Response"}
    B -- Valid --> C["Return Result"]
    B -- Invalid --> D{"Step 3: Retry Available?"}
    D -- Yes --> E["Step 4: Build Repair Prompt"]
    E --> F["Step 5: Regenerate Response"]
    F --> B
    D -- No --> G["Return Error"]
```

### Retry Policy

| Property               | Value                       |
|------------------------|-----------------------------|
| Initial generation     | 1                           |
| Maximum repair retries | 2                           |
| Maximum LLM calls      | 3                           |
| Retry condition        | Invalid structured response |
| Success condition      | Validation passes           |
| Failure condition      | Retry limit exhausted       |
| LLM execution errors   | Return immediately          |

The repair workflow uses a Generator–Validator architecture
with iterative refinement and bounded retries.

## Prompt Registry

A Prompt Registry provides centralized storage and
retrieval of reusable prompts.

The application uses an in-memory registry implemented
using native Go maps.

### Prompt Definition

```go
type PromptDefinition struct {
Name     string
Version  string
Template string
}
```

### Registry Structure

```go
type Registry struct {
prompts        map[string]map[string]PromptDefinition
activeVersions map[string]string
}
```

| Field          | Responsibility             |
|----------------|----------------------------|
| prompts        | Stores all prompt versions |
| activeVersions | Tracks active versions     |

### Registry Operations

| Method   | Responsibility                |
|----------|-------------------------------|
| Register | Registers a prompt version    |
| Get      | Retrieves a specified version |
| Activate | Changes the active version    |
| Active   | Retrieves the active prompt   |

### Registered Prompts

| Name                     | Version | Description                        |
|--------------------------|---------|------------------------------------|
| complaint-classification | 1.0     | Original structured prompt         |
| complaint-classification | 2.0     | Adds explicit fraud prioritization |

Version 2.0 adds a rule to prioritize FRAUD when a
complaint describes an unauthorized transaction and
also mentions charges.

### Prompt Version Management Rules

- Each prompt has a logical name and version.
- Duplicate name and version combinations are rejected.
- The first registered version becomes active.
- Registering another version does not automatically activate it.
- Only registered versions can be activated.
- Previous versions remain available.
- Versions use explicit string identifiers.
- No automatic semantic version ordering is performed.

### Prompt Lifecycle

```mermaid
flowchart TD
    A["Step 1: Register Version 1.0"]
    A --> B["Step 2: Version 1.0 Becomes Active"]
    B --> C["Step 3: Register Version 2.0"]
    C --> D["Step 4: Activate Version 2.0"]
    D --> E["Step 5: Execute Active Prompt"]
    E --> F["Step 6: Rollback to Version 1.0"]
    style D fill: #e8f5e9, stroke: #388e3c, color: #000
```

### Prompt Activation

```go
registry.Activate("complaint-classification", "2.0")
```

### Active Prompt Retrieval

```go
definition, err := registry.Active(
"complaint-classification",
)
```

### Prompt Rollback

```go
registry.Activate("complaint-classification", "1.0")
```

Rollback switches the active version without deleting or
modifying previous prompt definitions.

Rollback changes are limited to the current process
because the registry is in-memory.

## UML Class Diagram

```mermaid
classDiagram
    class PromptDefinition {
        +string Name
        +string Version
        +string Template
    }

    class Registry {
        -map prompts
        -map activeVersions
        +Register(definition) error
        +Get(name, version) PromptDefinition, error
        +Activate(name, version) error
        +Active(name) PromptDefinition, error
    }

    class TemplateEngine {
        +Render(template, variables) string, error
    }

    class Client {
        <<interface>>
        +Generate(ctx, request) Response, error
    }

    class OllamaClient {
        +Generate(ctx, request) Response, error
    }

    class Application {
        +RunPromptRegistry(ctx, client) error
        +GenerateRegisteredComplaintResult(ctx, client, registry, complaint)
    }

Registry "1" o-- "*" PromptDefinition: stores
Application ..> Registry: retrieves
Application ..> TemplateEngine: renders
Application ..> Client: invokes
Client <|.. OllamaClient: implements
```

In Go, the UML class diagram represents packages,
structs, interfaces and their relationships.

## UML Sequence Diagram

```mermaid
sequenceDiagram
    autonumber
    actor U as User
    participant A as Application
    participant R as Registry
    participant T as TemplateEngine
    participant L as OllamaClient
    participant O as Ollama
    participant V as Validator
    U ->> A: Run registry demo
    A ->> R: Register version 1.0
    A ->> R: Register version 2.0
    A ->> R: Activate version 2.0
    A ->> R: Retrieve active prompt
    R -->> A: PromptDefinition
    A ->> T: Render prompt
    T -->> A: Rendered prompt
    A ->> L: Generate response
    L ->> O: HTTP request with JSON Schema
    O -->> L: JSON response
    L -->> A: Generated text
    A ->> V: Validate response
    V -->> A: ComplaintResult
    A ->> R: Activate version 1.0
    A -->> U: Result and rollback status
```

## Guardrails

| Guardrail                     | Purpose                                        |
|-------------------------------|------------------------------------------------|
| Prompt instructions           | Guide model behavior                           |
| Missing variable validation   | Reject incomplete templates                    |
| JSON mode                     | Constrain JSON generation                      |
| JSON Schema                   | Constrain output structure                     |
| Go struct validation          | Validate expected types and fields             |
| Business validation           | Validate category and department relationships |
| Bounded retries               | Prevent unlimited repair attempts              |
| Duplicate version prevention  | Prevent accidental prompt overwrites           |
| Version activation validation | Prevent activation of nonexistent versions     |

Prompt instructions are not deterministic security controls.

## Architecture and Execution Patterns

| Pattern              | Implementation                                      |
|----------------------|-----------------------------------------------------|
| Sequential Pipeline  | Complaint summarization, classification and routing |
| Generator–Validator  | LLM generation followed by validation               |
| Iterative Refinement | Invalid response correction                         |
| Feedback Loop        | Validation errors supplied to the LLM               |
| Bounded Retry        | Limited repair attempts                             |
| Registry             | Centralized prompt management                       |
| Versioned Registry   | Prompt version storage and activation               |

## Design Patterns and Principles

| Pattern or Principle   | Project Implementation                               |
|------------------------|------------------------------------------------------|
| Strategy Selection     | Zero-shot, one-shot and few-shot selection           |
| Adapter                | OllamaClient adapts the Client interface             |
| Dependency Injection   | Client and registry passed to functions              |
| Dependency Inversion   | Application depends on Client interface              |
| DTO                    | Request, Response, ComplaintResult                   |
| Single Responsibility  | Dedicated registry, prompt and validation components |
| Separation of Concerns | Separate app, llm, prompt and structured packages    |
| Compositional Design   | Reusable prompt components                           |
| Pipeline               | Sequential prompt chaining                           |
| Data Mapping           | JSON mapped into Go structs                          |
| Validator              | Deterministic structured output checks               |
| Generator–Validator    | Generation followed by validation                    |
| Feedback Loop          | Validation information supplied to repair prompt     |
| Defense in Depth       | Multiple validation layers                           |
| Bounded Retry          | Maximum two repair attempts                          |
| Registry               | Centralized registration and retrieval               |
| Versioned Registry     | Multiple prompt versions                             |
| Encapsulation          | Unexported registry maps                             |
| Open/Closed Principle  | Reuse execution logic for new prompt versions        |
| DRY                    | Shared prompt and generation components              |
| Fail-Fast              | Immediate return on execution errors                 |
| KISS                   | Native Go packages and simple implementations        |

### Strategy Selection

Selects the required prompting technique.

```go
prompt.BuildPrompt(prompt.FewShot, complaint)
```

The implementation uses switch-based strategy selection
rather than separate polymorphic Strategy objects.

### Adapter

OllamaClient adapts the provider-independent Client
interface to the Ollama REST API.

### Dependency Injection and Dependency Inversion

Application functions receive an llm.Client interface
instead of creating a concrete OllamaClient internally.

Registry instances are also supplied externally.

This supports independent unit testing.

### Single Responsibility and Separation of Concerns

- Registry manages prompt definitions.
- TemplateEngine renders prompts.
- OllamaClient communicates with the model.
- Validator checks output.
- Application coordinates workflows.

### Compositional Design and Pipeline

Reusable prompt components are combined into prompts.

Prompt chaining executes multiple processing stages
sequentially.

Prompt composition is not the formal GoF Composite Pattern.

### Data Mapping and DTO

JSON responses are deserialized into Go structs.

This is data conversion rather than the database Data
Mapper Pattern.

### Generator–Validator and Feedback Loop

The LLM generates output which deterministic Go logic
validates.

Invalid output can be repaired by supplying validation
feedback to the model.

### Defense in Depth and Bounded Retry

JSON Schema, local structure checks and business rules
provide multiple validation layers.

Repair attempts are limited to avoid uncontrolled
execution.

### Registry Pattern

Centralizes prompt registration and retrieval.

```go
registry.Register(prompt.PromptDefinition{
Name:     "complaint-classification",
Version:  "1.0",
Template: prompt.StructuredComplaintTemplate,
})
```

### Versioned Registry

Multiple versions are retained under one logical name.

```go
registry.Get("complaint-classification", "1.0")
registry.Get("complaint-classification", "2.0")
```

### Encapsulation

Internal registry maps are unexported.

External packages access registered prompts through
the public Registry methods.

### Open/Closed Principle

New prompt versions can reuse existing registry,
template rendering and LLM execution logic.

The current application still requires changes to seed
new definitions and extend hard-coded business rules.

### DRY, Fail-Fast and KISS

The application reuses generation, rendering and
validation components, returns errors when necessary,
and avoids unnecessary frameworks.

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
    │   ├── structured_output_test.go
    │   ├── validated_output.go
    │   ├── validated_output_test.go
    │   ├── repaired_output.go
    │   ├── repaired_output_test.go
    │   ├── prompt_registry.go
    │   └── prompt_registry_test.go
    ├── llm/
    │   ├── client.go
    │   ├── ollama.go
    │   ├── ollama_test.go
    │   ├── ollama_format_test.go
    │   └── ollama_schema_test.go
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
    │   ├── structured.go
    │   ├── repair.go
    │   ├── repair_test.go
    │   ├── registry.go
    │   └── registry_test.go
    └── structured/
        ├── complaint.go
        ├── complaint_test.go
        ├── schema.go
        ├── validator.go
        └── validator_test.go
```

## Prerequisites

- Golang
- GoLand
- Git
- Ollama
- llama3.2:3b

## Model Setup

```bash
ollama pull llama3.2:3b
ollama list
```

Start Ollama if it is not already running.

```bash
ollama serve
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

## Run Prompt Engineering Demo

```bash
go run . --engineering
```

## Run Prompt Chaining Demo

```bash
go run . --chain
```

## Run Structured Output Demo

```bash
go run . --structured
```

## Run Validated Output Demo

```bash
go run . --validated
```

## Run Automatic Output Repair Demo

```bash
go run . --repair
```

## Run Prompt Registry Demo

```bash
go run . --registry
```

Example output:

```text
Registered versions: 1.0, 2.0
Initial active version: 1.0
Activated version: 2.0
Category: FRAUD
Department: Fraud Operations
Rollback successful. Active version: 1.0
```

The classification is an expected example rather than
a guaranteed model response.

## Format

```bash
go fmt ./...
```

## Unit Tests

```bash
go test -v ./...
```

Unit tests use mock LLM responses and local HTTP
test servers.

A running Ollama instance is not required for unit tests.

| Milestone | Total Tests | Status               |
|-----------|------------:|----------------------|
| V1.0      |           3 | Passed               |
| V1.1      |           7 | Passed               |
| V1.2      |          14 | Passed               |
| V1.3      |          20 | Passed               |
| V1.4      |          27 | Passed               |
| V1.5      |          32 | Passed               |
| V1.6      |          40 | Passed               |
| V1.7      |          51 | Passed               |
| V1.8      |          58 | Passed               |
| V1.9      | 68 expected | Pending verification |

## Static Analysis

```bash
go vet ./...
```

## Build

```bash
go build ./...
```

## Project Roadmap

| Version | Milestone                                   | Status      |
|---------|---------------------------------------------|-------------|
| V1.0    | Project Foundation                          | Completed   |
| V1.1    | Ollama LLM Client and Generation Parameters | Completed   |
| V1.2    | Prompt Templates and Variable Injection     | Completed   |
| V1.3    | Zero-Shot, One-Shot and Few-Shot Prompting  | Completed   |
| V1.4    | Role, Instruction and Context Engineering   | Completed   |
| V1.5    | Prompt Composition and Chaining             | Completed   |
| V1.6    | Structured JSON Output                      | Completed   |
| V1.7    | JSON Schema and Go Struct Validation        | Completed   |
| V1.8    | Automatic Output Repair and Retry           | Completed   |
| V1.9    | Prompt Registry and Version Management      | In Progress |
| V1.10   | Prompt Security                             | Pending     |
| V1.11   | Prompt Evaluation                           | Pending     |
| V2.0    | REST API and UI                             | Pending     |

## Current Limitations

- In-memory prompt storage.
- No persistent version management.
- No automatic semantic version ordering.
- No concurrent registry updates.
- No automated prompt deployment.
- No automated comparison of prompt versions.
- No production-grade security or monitoring.
- The registry demonstration does not automatically
  repair invalid output.
- Category and department validation does not guarantee
  that the LLM correctly understood a complaint.

## References

- https://docs.ollama.com/api/generate
- https://json-schema.org/
- https://pkg.go.dev/text/template
- https://pkg.go.dev/encoding/json
- https://pkg.go.dev/testing

## Disclaimer

This project is developed exclusively for educational
and learning purposes.

It is not intended for commercial use or production
deployment.

The implementation is a proof of concept designed to
demonstrate AI engineering concepts, software architecture,
design patterns and engineering practices.

All business data used in this project is synthetic.

The application does not process real customer information
or perform actual banking complaint routing.
