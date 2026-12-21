# Prompt and Structured Output Engineering Platform

A native Golang implementation exploring prompt engineering,
prompt templates, in-context learning, context engineering,
prompt chaining, structured LLM outputs, JSON Schema,
output validation and prompt evaluation using Ollama.

## Business Problem

Enterprise applications integrating Large Language Models
require consistent, reusable and machine-readable responses.

Unstructured and invalid model responses can cause
downstream processing failures and incorrect business decisions.

This project explores practical techniques for constructing,
composing, orchestrating and validating LLM responses.

## Project Information

| Property              | Value              |
|-----------------------|--------------------|
| Project ID            | P017               |
| Current milestone     | V1.7               |
| Application version   | 1.7.0              |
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
- JSON Schema
- Schema-constrained generation
- Required field validation
- Data type validation
- Enum validation
- Unknown field validation
- Cross-field business rule validation
- Deterministic output guardrails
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
- JSON Schema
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
    B --> I["Schema Validation Workflow"]
    D --> J["Step 3: Template Engine"]
    E --> J
    F --> J
    G --> J
    H --> J
    I --> J
    J --> K["Step 4: Rendered Prompt and Selected Format"]
    C --> L["Step 5: LLM Client Interface"]
    K --> L
    L --> M["Step 6: OllamaClient"]
    M --> N["Step 7: Go HTTP Client"]
    N --> O["Step 8: Ollama - llama3.2:3b"]
    O --> P["Step 9: Generated Response"]
    P -->|" Intermediate chain stage "| G
    P -->|" Structured mode "| Q["Step 10A: JSON Deserialization"]
    P -->|" Validated mode "| R["Step 10B: Structure and Business Validation"]
    P -->|" Text or final chain result "| T["Step 12: Display Result"]
    Q --> S["Step 11: Go Domain Struct"]
    R -->|Valid| S
    R -->|Invalid| U["Return Error"]
    S --> T
    style J fill: #e3f2fd, stroke: #1976d2, color: #000
    style O fill: #fff3e0, stroke: #f57c00, color: #000
    style R fill: #e3f2fd, stroke: #1976d2, color: #000
    style U fill: #ffebee, stroke: #d32f2f, color: #000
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
- Reusable instructions and labelled examples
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
- JSON serialization and deserialization
- Typed Go domain struct
- JSON-to-struct mapping
- Malformed JSON handling
- JSON field type error handling
- Backward-compatible LLM requests
- Independent unit tests

Status: Completed and verified.

## V1.7 — JSON Schema and Go Struct Validation

- JSON Schema definition
- Schema-constrained generation
- Dynamic format parameter using Go any
- Raw JSON Schema serialization
- Required field validation
- Unknown field validation
- Data type validation
- Enum validation
- Cross-field business validation
- Deterministic output guardrails
- Shared generation logic
- Backward-compatible JSON mode
- Independent unit tests

Status: Implementation provided; verification pending.

## LLM Generation Parameters

| Parameter   | Value | Purpose                                          |
|-------------|------:|--------------------------------------------------|
| Temperature |   0.2 | Controls sampling randomness                     |
| Top-K       |    40 | Restricts sampling to the K most probable tokens |
| Top-P       |   0.9 | Restricts sampling using cumulative probability  |
| Num Predict |   150 | Maximum generated tokens                         |

Prompting strategies use identical generation
parameters for consistent experimentation.

## Business Use Case

Analyze synthetic banking customer complaints through
summarization, classification and department recommendation.

| Category | Description                 | Department          |
|----------|-----------------------------|---------------------|
| BILLING  | Incorrect charges and fees  | Billing Operations  |
| FRAUD    | Unauthorized transactions   | Fraud Operations    |
| PAYMENTS | Payment and transfer issues | Payments Operations |
| SERVICE  | Customer service issues     | Customer Service    |

The application validates generated category and
department values against predefined business rules.

The application does not perform actual complaint routing,
execute financial transactions or access customer accounts.

## Prompt Engineering Techniques

| Technique                 | Description                             |
|---------------------------|-----------------------------------------|
| Zero-Shot                 | Task instructions without examples      |
| One-Shot                  | One labelled example                    |
| Few-Shot                  | Multiple labelled examples              |
| Role-Based                | Assigns a domain-specific role          |
| Instruction-Based         | Defines explicit rules                  |
| Context-Based             | Provides contextual information         |
| Combined                  | Combines role, instructions and context |
| Prompt Composition        | Combines reusable prompt components     |
| Prompt Chaining           | Connects sequential LLM tasks           |
| Structured Output         | Requests machine-readable responses     |
| Schema-Constrained Output | Constrains generation using JSON Schema |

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
within a single prompt rather than separate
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

| Stage          | Input                | Output     |
|----------------|----------------------|------------|
| Summarization  | Original complaint   | Summary    |
| Classification | Summary              | Category   |
| Routing        | Summary and category | Department |

### Architecture and Execution Patterns

| Property         | Implementation                  |
|------------------|---------------------------------|
| Architecture     | Pipeline Architecture           |
| Execution        | Sequential Prompt Chaining      |
| Orchestration    | Application-controlled workflow |
| Chain length     | Three LLM calls                 |
| Failure handling | Stop on first error             |
| Autonomous agent | Not implemented                 |

The application determines the sequence of LLM calls.
The model does not dynamically select the next task.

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

JSON generation is enabled using the format parameter.

```json
{
  "model": "llama3.2:3b",
  "prompt": "Classify the complaint and return JSON",
  "stream": false,
  "format": "json"
}
```

JSON mode constrains syntax but does not guarantee
required fields or correct business values.

### JSON Serialization

Go request structs are converted into JSON
before transmission to Ollama.

```go
Format any `json:"format,omitempty"`
```

An unset format is omitted from existing text
generation requests.

The format supports a JSON mode string or a
JSON Schema object.

### JSON Deserialization

Generated JSON is converted into a Go struct.

```go
type ComplaintResult struct {
Category   string `json:"category"`
Department string `json:"department"`
}
```

```go
json.Unmarshal([]byte(text), &result)
```

### Two-Level JSON Processing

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

## JSON Schema

JSON Schema describes the expected structure,
properties, data types and constraints of JSON data.

The project defines the following schema.

```json
{
  "type": "object",
  "properties": {
    "category": {
      "type": "string",
      "enum": [
        "BILLING",
        "FRAUD",
        "PAYMENTS",
        "SERVICE"
      ]
    },
    "department": {
      "type": "string",
      "enum": [
        "Billing Operations",
        "Fraud Operations",
        "Payments Operations",
        "Customer Service"
      ]
    }
  },
  "required": [
    "category",
    "department"
  ],
  "additionalProperties": false
}
```

### JSON Schema Properties

| Property             | Purpose                       |
|----------------------|-------------------------------|
| type                 | Defines expected data type    |
| properties           | Defines supported JSON fields |
| enum                 | Restricts allowed values      |
| required             | Defines mandatory properties  |
| additionalProperties | Controls extra fields         |

### Schema-Constrained Generation

The schema is passed to Ollama through the
format parameter.

```go
Format: json.RawMessage(structured.ComplaintSchema)
```

RawMessage ensures that the schema is serialized
as a JSON object rather than an escaped string.

### JSON Mode vs. JSON Schema

| Property             | JSON Mode            | JSON Schema                      |
|----------------------|----------------------|----------------------------------|
| Output format        | JSON                 | JSON with structural constraints |
| Required fields      | Not enforced by mode | Defined by schema                |
| Data types           | Unrestricted by mode | Defined by schema                |
| Enum values          | Unrestricted by mode | Defined by schema                |
| Extra fields         | Unrestricted by mode | Configurable                     |
| Business correctness | Not guaranteed       | Not guaranteed                   |

## Output Validation

The application implements three validation levels.

| Level                | Responsibility                                 |
|----------------------|------------------------------------------------|
| Syntax validation    | Validate JSON syntax                           |
| Structure validation | Validate expected fields and compatible types  |
| Business validation  | Validate category and department relationships |

The schema is used during generation.

Post-generation checks are implemented using native
Go code rather than a general-purpose JSON Schema
validation library.

### Required and Unknown Field Validation

The generated object must contain exactly the two
expected properties: category and department.

```go
if len(fields) != 2 ||
fields["category"] == nil ||
fields["department"] == nil {

return ComplaintResult{}, fmt.Errorf(
"expected category and department fields only",
)
}
```

### Enum Validation

The category is checked against the supported
business category mapping.

```go
expectedDepartment, exists := departments[result.Category]

if !exists {
return fmt.Errorf(
"invalid category: %s",
result.Category,
)
}
```

### Cross-Field Business Validation

The department must match the complaint category.

```go
if result.Department != expectedDepartment {
return fmt.Errorf(
"expected department: %s",
expectedDepartment,
)
}
```

### Validation Flow

```mermaid
flowchart TD
    A["Step 1: Generated JSON"]
    A --> B{"Step 2: Valid JSON Object?"}
    B -->|No| G["Return Error"]
    B -->|Yes| C{"Step 3: Expected Fields?"}
    C -->|No| G
    C -->|Yes| D{"Step 4: Compatible Field Types?"}
    D -->|No| G
    D -->|Yes| E{"Step 5: Valid Category?"}
    E -->|No| G
    E -->|Yes| F{"Step 6: Correct Department?"}
    F -->|No| G
    F -->|Yes| H["Step 7: Accept Result"]
    style G fill: #ffebee, stroke: #d32f2f, color: #000
    style H fill: #e8f5e9, stroke: #388e3c, color: #000
```

## Output Guardrails

The project implements multiple output protection layers.

| Guardrail                 | Implementation                                |
|---------------------------|-----------------------------------------------|
| Generation-time guardrail | JSON Schema supplied to Ollama                |
| Structure guardrail       | Go JSON decoding and expected-field checks    |
| Business guardrail        | Deterministic category and department mapping |

These guardrails validate output structure and business
consistency but do not guarantee semantic correctness.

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
        +RunValidatedOutput(ctx, client) error
        +GenerateValidatedComplaintResult(ctx, client, complaint) ComplaintResult, error
    }

    class ChainResult {
        +Summary string
        +Category string
        +RoutingTeam string
    }

    class ComplaintSchema {
        +ComplaintSchema string
    }

    class ComplaintResult {
        +Category string
        +Department string
    }

    class StructuredParser {
        +ParseComplaintResult(text) ComplaintResult, error
    }

    class ComplaintValidator {
        +ParseValidatedComplaintResult(text) ComplaintResult, error
        +ValidateComplaintResult(result) error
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
        +Format any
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
    Application ..> ComplaintValidator
    Application ..> ComplaintSchema
    ComplaintValidator ..> StructuredParser
    ComplaintValidator ..> ComplaintResult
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
    participant V as ComplaintValidator
    U ->> A: Step 1: Run --validated
    A ->> T: Step 2: Render structured prompt
    T -->> A: Step 3: Rendered prompt
    A ->> C: Step 4: Generate with JSON Schema
    C ->> O: Step 5: HTTP request
    O -->> C: Step 6: Generated response
    C -->> A: Step 7: JSON text
    A ->> V: Step 8: ParseValidatedComplaintResult
    V ->> V: Step 9: Validate expected fields
    V ->> V: Step 10: Deserialize struct
    V ->> V: Step 11: Validate business rules

    alt Valid output
        V -->> A: Step 12: Validated result
        A -->> U: Step 13: Display result
    else Invalid output
        V -->> A: Step 12: Validation error
        A -->> U: Step 13: Display error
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
    │   ├── prompt_engineering_test.go
    │   ├── prompt_chain.go
    │   ├── prompt_chain_test.go
    │   ├── structured_output.go
    │   ├── structured_output_test.go
    │   ├── validated_output.go
    │   └── validated_output_test.go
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
    │   └── structured.go
    └── structured/
        ├── complaint.go
        ├── complaint_test.go
        ├── schema.go
        ├── validator.go
        └── validator_test.go
```

## Design Patterns and Principles

| Pattern or Principle      | Project Implementation                          | Benefit                   |
|---------------------------|-------------------------------------------------|---------------------------|
| Validator Pattern Concept | Dedicated complaint validator                   | Reusable validation       |
| Defense in Depth          | Generation and post-generation controls         | Layered protection        |
| DTO                       | ComplaintResult, ChainResult, Request, Response | Structured data transfer  |
| Data Mapping              | JSON-to-Go struct conversion                    | Typed domain data         |
| Pipeline                  | Sequential prompt chain and validation          | Clear processing stages   |
| Compositional Design      | Reusable prompt components                      | Flexible construction     |
| Strategy Selection        | Runtime prompting modes                         | Behavior selection        |
| Adapter                   | OllamaClient                                    | Provider abstraction      |
| Dependency Injection      | Client passed into application functions        | Loose coupling            |
| Dependency Inversion      | Application depends on llm.Client               | Provider independence     |
| Single Responsibility     | Dedicated parser and validator                  | Focused responsibilities  |
| Separation of Concerns    | app, llm, prompt and structured packages        | Maintainability           |
| Encapsulation             | Private fields and helper functions             | Controlled access         |
| DRY                       | Shared generation methods                       | Reduced duplication       |
| Fail-Fast                 | Stop on inference or validation errors          | Reject invalid processing |
| KISS                      | Native Go libraries                             | Reduced complexity        |
| Open/Closed Principle     | Provider abstraction                            | Extensibility             |

### Validator Pattern Concept

Validation rules are maintained separately from
LLM generation and application workflows.

```go
func ValidateComplaintResult(
result ComplaintResult,
) error
```

This improves testability, maintainability and reuse.

### Defense in Depth

Multiple independent protection layers reduce
reliance on a single validation mechanism.

```mermaid
flowchart TD
    A["Step 1: Schema-Constrained Generation"]
    A --> B["Step 2: JSON Syntax Validation"]
    B --> C["Step 3: Structure Validation"]
    C --> D["Step 4: Business Validation"]
    D --> E["Step 5: Validated Result"]
```

### Data Transfer Object Pattern

DTOs transfer structured data across application boundaries.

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

Generated JSON is mapped to typed Go structs.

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
    D["Step 4: Routing"]
    A --> B --> C --> D
```

The structured-output workflow also uses a sequential
generation, parsing and validation pipeline.

### Compositional Design

Complex prompts are constructed from reusable components.

```go
const StructuredComplaintTemplate = roleComponent +
instructionComponent + `

Classify the customer complaint and return JSON.
`
```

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

The project uses conditional strategy selection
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
func GenerateValidatedComplaintResult(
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

    Application ..> Client: depends on
    Client <|.. OllamaClient
    Client <|.. MockClient
```

### Single Responsibility Principle

Each component has a focused responsibility.

- Application: Coordinates use cases.
- TemplateEngine: Renders templates.
- BuildPrompt: Constructs shot-based prompts.
- BuildEngineeredPrompt: Constructs engineered prompts.
- ExecutePromptChain: Orchestrates sequential stages.
- generateChainStep: Executes one chain stage.
- generateComplaintResponse: Generates complaint responses.
- ParseComplaintResult: Deserializes JSON.
- ParseValidatedComplaintResult: Validates structure.
- ValidateComplaintResult: Enforces business rules.
- OllamaClient: Communicates with Ollama.

### Separation of Concerns

The application separates responsibilities into packages.

- app: Workflow orchestration.
- llm: LLM integration and data models.
- prompt: Prompt construction and rendering.
- structured: Domain objects, schema, parsing and validation.

### Encapsulation

Internal client configuration uses unexported fields.

```go
type OllamaClient struct {
baseURL    string
model      string
httpClient *http.Client
}
```

Shared execution helper functions are also unexported.

### DRY — Don't Repeat Yourself

Shared prompt templates and generation logic
are defined once and reused.

JSON mode and schema-constrained mode use the same
generateComplaintResponse function.

### Fail-Fast Principle

Invalid responses return an error immediately.

```go
if err != nil {
return ComplaintResult{}, err
}
```

Invalid output is not processed further.

### KISS — Keep It Simple

The project uses native Go libraries, small functions
and direct validation logic.

No additional JSON Schema validation framework
is required for the current proof of concept.

### Open/Closed Principle

Additional LLM providers can implement the Client
interface without modifying application workflows.

The Format field supports additional output formats
without changing the Generate method signature.

Individual providers must support the requested format.

The current prompting modes, fixed chain stages and
business validation rules still require code changes
when their behavior changes.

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

Start Ollama if not already running.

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

Illustrative result:

```text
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

## Run Validated Output Demo

```bash
go run . --validated
```

Illustrative successful result:

```text
Complaint: Someone used my credit card without permission.
Category: FRAUD
Department: Fraud Operations
Validation: PASSED
```

Illustrative validation error:

```text
expected department: Fraud Operations
```

Actual model responses may vary.

## Run Unit Tests

```bash
go test ./... -v
```

Expected total: 51 unit tests.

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

- Sequential LLM requests increase latency and token usage.
- Incorrect intermediate responses can affect subsequent stages.
- JSON Schema does not guarantee semantic correctness.
- Post-generation validation implements project-specific checks,
  not a general-purpose JSON Schema validator.
- Duplicate JSON property names are not explicitly rejected.
- Schema constraints and Go business rules must be maintained
  consistently when supported categories change.
- Automatic output repair and retries are not implemented.
- Prompt injection protection is not implemented.
- Routing is an informational recommendation only.
- Autonomous agent execution is not implemented.

## Project Roadmap

| Version | Milestone                                   | Status      |
|---------|---------------------------------------------|-------------|
| V1.0    | Golang Project Foundation                   | Completed   |
| V1.1    | Ollama LLM Client and Generation Parameters | Completed   |
| V1.2    | Prompt Templates and Variable Injection     | Completed   |
| V1.3    | Zero-Shot, One-Shot and Few-Shot Prompting  | Completed   |
| V1.4    | Role, Instruction and Context Engineering   | Completed   |
| V1.5    | Prompt Composition and Chaining             | Completed   |
| V1.6    | Structured JSON Output                      | Completed   |
| V1.7    | JSON Schema and Go Struct Validation        | In Progress |
| V1.8    | Output Repair and Retry                     | Pending     |
| V1.9    | Prompt Registry and Versioning              | Pending     |
| V1.10   | Prompt Security and Guardrails              | Pending     |
| V1.11   | Prompt Evaluation and Benchmarking          | Pending     |
| V2.0    | REST API and Integrated UI                  | Pending     |

## References

- [Ollama Generate API](https://docs.ollama.com/api/generate)
- [JSON Schema](https://json-schema.org/)
- [Go encoding/json](https://pkg.go.dev/encoding/json)

## Disclaimer

This project is developed exclusively for educational
and learning purposes.

It is not intended for commercial use or production
deployment.

The implementation is a proof of concept designed to
demonstrate AI concepts, software architecture,
design patterns and engineering practices.

All business data used in this project is synthetic.
