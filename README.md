
# Prompt and Structured Output Engineering Platform

A native Golang implementation exploring prompt engineering,
prompt templates, in-context learning, context engineering,
prompt chaining, structured LLM outputs, JSON Schema,
deterministic validation and automatic output repair using Ollama.

## Business Problem

Enterprise applications integrating Large Language Models
require consistent, reusable and machine-readable responses.

Invalid model-generated responses can cause downstream
processing failures and unreliable business decisions.

This project explores practical techniques for constructing,
composing, validating and correcting LLM responses.

## Project Information

| Property | Value |
|---|---|
| Project ID | P017 |
| Current milestone | V1.8 |
| Application version | 1.8.0 |
| Language | Golang |
| IDE | GoLand |
| Dependency management | Go Modules |
| LLM runtime | Ollama |
| Model | llama3.2:3b |
| HTTP client | Go net/http |
| JSON processing | Go encoding/json |
| Template engine | Go text/template |
| Testing | Go testing package |
| Business domain | Banking |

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
- JSON serialization and deserialization
- JSON-to-Go struct mapping
- Type-safe LLM integration
- JSON Schema
- Schema-constrained generation
- Required field validation
- Data type validation
- Enum validation
- Unknown field validation
- Cross-field business validation
- Deterministic output guardrails
- Corrective prompting
- Validation feedback loops
- Automatic output repair
- Bounded retry mechanisms
- Generator-Validator architecture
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
    B --> H["Structured Output"]
    B --> I["Schema Validation"]
    B --> J["Automatic Repair Workflow"]

    D --> K["Step 3: Template Engine"]
    E --> K
    F --> K
    G --> K
    H --> K
    I --> K
    J --> K

    K --> L["Step 4: Rendered Prompt"]

    C --> M["Step 5: LLM Client Interface"]
    L --> M

    M --> N["Step 6: OllamaClient"]
    N --> O["Step 7: Go HTTP Client"]
    O --> P["Step 8: Ollama - llama3.2:3b"]
    P --> Q["Step 9: Generated Response"]

    Q -->|"Intermediate Chain Stage"| G
    Q -->|"Structured Mode"| R["Step 10A: JSON Deserialization"]
    Q -->|"Validated or Repair Mode"| S["Step 10B: Deterministic Validation"]
    Q -->|"Text or Final Chain Result"| W["Step 13: Display Result"]

    S --> T{"Step 11: Valid Output?"}

    T -->|Yes| V["Step 12: Go Domain Struct"]
    T -->|No| U{"Repair Mode and Retry Available?"}

    U -->|Yes| J
    U -->|No| X["Return Error"]

    R --> V
    V --> W

    style P fill:#fff3e0,stroke:#f57c00,color:#000
    style S fill:#e3f2fd,stroke:#1976d2,color:#000
    style J fill:#f3e5f5,stroke:#7b1fa2,color:#000
    style X fill:#ffebee,stroke:#d32f2f,color:#000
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
- Dynamic variable injection
- Missing variable validation
- Template rendering
- Banking complaint analysis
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

Status: Completed and verified.

## V1.6 — Structured JSON Output

- Ollama JSON mode
- Optional output format parameter
- Structured JSON prompt
- JSON serialization and deserialization
- Typed Go domain struct
- JSON-to-struct mapping
- Malformed JSON handling
- JSON field type error handling
- Backward-compatible LLM requests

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

Status: Completed and verified.

## V1.8 — Automatic Output Repair and Retry

- Corrective prompting
- Validation error feedback
- Previous response injection
- Automatic output repair
- Generator-Validator architecture
- Iterative refinement
- Bounded retry mechanism
- Retry termination conditions
- Shared LLM execution logic
- Independent unit tests

Status: Implementation provided; verification pending.

## LLM Generation Parameters

| Parameter | Value | Purpose |
|---|---:|---|
| Temperature | 0.2 | Controls sampling randomness |
| Top-K | 40 | Restricts sampling to the K most probable tokens |
| Top-P | 0.9 | Restricts sampling using cumulative probability |
| Num Predict | 150 | Maximum generated tokens |

Initial generation and corrective generation use
the same model and generation parameters.

## Business Use Case

Analyze synthetic banking customer complaints through
summarization, classification and department recommendation.

| Category | Description | Department |
|---|---|---|
| BILLING | Incorrect charges and fees | Billing Operations |
| FRAUD | Unauthorized transactions | Fraud Operations |
| PAYMENTS | Payment and transfer issues | Payments Operations |
| SERVICE | Customer service issues | Customer Service |

The application validates generated categories and
departments against predefined business rules.

Invalid responses can be corrected through the
automatic output repair workflow.

The application does not perform actual complaint routing,
execute financial transactions or access customer accounts.

## Prompt Engineering Techniques

| Technique | Description |
|---|---|
| Zero-Shot | Task instructions without examples |
| One-Shot | One labelled example |
| Few-Shot | Multiple labelled examples |
| Role-Based | Assigns a domain-specific role |
| Instruction-Based | Defines explicit rules |
| Context-Based | Provides relevant information |
| Combined | Combines role, instructions and context |
| Prompt Composition | Combines reusable prompt components |
| Prompt Chaining | Connects sequential LLM tasks |
| Structured Output | Requests machine-readable responses |
| Schema-Constrained Output | Constrains generation using JSON Schema |
| Corrective Prompting | Uses validation feedback to repair output |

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

    classDef llm fill:#fff3e0,stroke:#f57c00,color:#000
    class C,F,I llm
```

### Context Propagation

Intermediate responses are passed explicitly between
independent LLM requests.

| Stage | Input | Output |
|---|---|---|
| Summarization | Original complaint | Summary |
| Classification | Summary | Category |
| Routing | Summary and category | Department |
| Output repair | Complaint, previous response and error | Corrected JSON |

## Structured Output

Structured output constrains LLM responses to a
machine-readable format.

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

```json
{
  "model": "llama3.2:3b",
  "prompt": "Classify the complaint and return JSON",
  "stream": false,
  "format": "json"
}
```

JSON mode constrains syntax but does not guarantee
required fields or valid business values.

### JSON Serialization

```go
Format any `json:"format,omitempty"`
```

An unset format is omitted from existing text
generation requests.

The format supports a JSON mode string or a
JSON Schema object.

### JSON Deserialization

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

| Layer | Purpose |
|---|---|
| Outer JSON | Ollama HTTP API response |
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

| Property | Purpose |
|---|---|
| type | Defines expected data type |
| properties | Defines supported fields |
| enum | Restricts allowed values |
| required | Defines mandatory fields |
| additionalProperties | Controls extra fields |

### Schema-Constrained Generation

```go
Format: json.RawMessage(structured.ComplaintSchema)
```

RawMessage ensures that the schema is serialized
as a JSON object rather than an escaped string.

### JSON Mode and JSON Schema

| Property | JSON Mode | JSON Schema |
|---|---|---|
| Output syntax | JSON | JSON |
| Required fields | Not enforced by mode | Defined by schema |
| Data types | Unrestricted by mode | Defined by schema |
| Enum values | Unrestricted by mode | Defined by schema |
| Extra fields | Unrestricted by mode | Configurable |
| Business correctness | Not guaranteed | Not guaranteed |

## Output Validation

| Validation Level | Responsibility |
|---|---|
| Syntax | Validate JSON syntax |
| Structure | Validate expected fields and compatible types |
| Business | Validate category and department relationship |

The schema constrains generation.

Post-generation checks are implemented using native
Go code rather than a general-purpose JSON Schema
validation library.

### Required and Unknown Field Validation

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
```

## Automatic Output Repair

Automatic output repair uses validation feedback
to request a corrected LLM response.

The workflow preserves the original complaint and
includes the previous invalid response and validation
error in a corrective prompt.

### Corrective Prompting

```text
Your previous response failed validation.

Previous response:
{
    "category": "FRAUD",
    "department": "Billing Operations"
}

Validation error:
expected department: Fraud Operations

Correct the response using the original complaint
and the classification rules.

Return only the corrected JSON object.
```

### Bounded Retry Configuration

```go
const maxRepairRetries = 2
```

| Configuration | Value |
|---|---:|
| Initial generation | 1 |
| Maximum corrective retries | 2 |
| Maximum total LLM calls | 3 |

### Automatic Repair Flow

```mermaid
flowchart TD

    A["Step 1: Customer Complaint"]
    A --> B["Step 2: Initial Generation"]
    B --> C["Step 3: Generated JSON"]
    C --> D["Step 4: Deterministic Validation"]

    D --> E{"Step 5: Valid Output?"}

    E -->|Yes| F["Step 6A: Return Result"]
    E -->|No| G{"Step 6B: Retry Available?"}

    G -->|Yes| H["Step 7: Construct Corrective Prompt"]
    H --> I["Step 8: Execute Repair Generation"]
    I --> C

    G -->|No| J["Step 9: Return Validation Error"]

    B -->|Request Failure| K["Return LLM Error"]
    I -->|Request Failure| K

    style F fill:#e8f5e9,stroke:#388e3c,color:#000
    style H fill:#f3e5f5,stroke:#7b1fa2,color:#000
    style J fill:#ffebee,stroke:#d32f2f,color:#000
```

### Retry Policy

| Scenario | Behavior |
|---|---|
| Initial output passes validation | Return immediately |
| Invalid JSON | Request corrective generation |
| Invalid required fields | Request corrective generation |
| Invalid category | Request corrective generation |
| Incorrect department mapping | Request corrective generation |
| Corrected output passes validation | Stop and return result |
| Retry limit reached | Return final validation error |
| LLM or template execution failure | Return error immediately |

Retries address output validation failures.

Network failures and provider errors are not
automatically retried in this milestone.

## Architecture and Execution Patterns

| Property | Implementation |
|---|---|
| Prompt chaining architecture | Sequential Pipeline |
| Repair architecture | Generator-Validator |
| Repair execution pattern | Iterative refinement |
| Orchestration | Application-controlled workflow |
| Validator | Deterministic Go functions |
| Repair termination | Successful validation or retry exhaustion |
| Autonomous agents | Not implemented |

The application controls workflow execution.

The model generates and corrects responses but
does not dynamically select tools or actions.

## Output Guardrails

| Guardrail | Implementation |
|---|---|
| Generation-time guardrail | JSON Schema supplied to Ollama |
| Structure guardrail | Go JSON decoding and field checks |
| Business guardrail | Deterministic category and department mapping |
| Execution guardrail | Bounded repair retry count |

These controls validate output structure, business
consistency and execution limits.

They do not guarantee semantic correctness or
provide comprehensive prompt injection protection.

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
        +RepairTemplate string
    }

    class TemplateEngine {
        +Render(templateText, variables) string, error
    }

    class Application {
        +RunPromptTemplate(ctx, client) error
        +RunPromptStrategies(ctx, client) error
        +RunPromptEngineering(ctx, client) error
        +RunPromptChain(ctx, client) error
        +RunStructuredOutput(ctx, client) error
        +RunValidatedOutput(ctx, client) error
        +RunRepairedOutput(ctx, client) error
    }

    class GenerationHelper {
        -generateComplaintResponse(ctx, client, complaint, format) string, error
        -generateFormattedResponse(ctx, client, renderedPrompt, format) string, error
    }

    class RepairWorkflow {
        +GenerateRepairedComplaintResult(ctx, client, complaint) ComplaintResult, error
        -generateRepairResponse(ctx, client, complaint, previousOutput, validationError) string, error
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
    Application ..> TemplateEngine
    Application ..> ChainResult
    Application ..> GenerationHelper
    Application ..> RepairWorkflow

    RepairWorkflow ..> GenerationHelper
    RepairWorkflow ..> ComplaintValidator
    RepairWorkflow ..> ComplaintSchema
    RepairWorkflow ..> PromptTemplates
    RepairWorkflow ..> TemplateEngine

    GenerationHelper ..> Client
    GenerationHelper ..> PromptTemplates
    GenerationHelper ..> TemplateEngine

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
    participant A as RepairWorkflow
    participant T as TemplateEngine
    participant O as Ollama
    participant V as ComplaintValidator

    U->>A: Step 1: Run --repair
    A->>T: Step 2: Render original prompt
    T-->>A: Step 3: Rendered prompt
    A->>O: Step 4: Initial generation
    O-->>A: Step 5: Generated JSON
    A->>V: Step 6: Validate output
    V-->>A: Step 7: Result or error

    loop Invalid response and retries available

        A->>T: Step 8: Render corrective prompt
        T-->>A: Step 9: Corrective prompt
        A->>O: Step 10: Generate corrected JSON
        O-->>A: Step 11: Corrected output
        A->>V: Step 12: Revalidate output
        V-->>A: Step 13: Result or error

    end

    alt Valid output
        A-->>U: Step 14A: Validated result
    else Retry limit exceeded
        A-->>U: Step 14B: Return validation error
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
    │   ├── validated_output_test.go
    │   ├── repaired_output.go
    │   └── repaired_output_test.go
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
    │   └── repair_test.go
    └── structured/
        ├── complaint.go
        ├── complaint_test.go
        ├── schema.go
        ├── validator.go
        └── validator_test.go
```

## Design Patterns and Principles

| Pattern or Principle | Project Implementation | Benefit |
|---|---|---|
| Generator-Validator | LLM generation and Go validation | Independent output checks |
| Feedback Loop | Validation error passed to LLM | Corrective refinement |
| Bounded Retry | Maximum two repair attempts | Predictable termination |
| Validator Pattern Concept | Dedicated validation functions | Reusable validation |
| Defense in Depth | Multiple validation layers | Layered protection |
| DTO | ComplaintResult, ChainResult, Request, Response | Structured data transfer |
| Data Mapping | JSON-to-Go conversion | Typed domain data |
| Pipeline | Sequential prompt chaining | Clear processing stages |
| Compositional Design | Reusable prompt components | Flexible construction |
| Strategy Selection | Runtime prompting modes | Behavior selection |
| Adapter | OllamaClient | Provider abstraction |
| Dependency Injection | Client supplied externally | Loose coupling |
| Dependency Inversion | Application depends on llm.Client | Provider independence |
| Single Responsibility | Separate generation and validation functions | Focused responsibilities |
| Separation of Concerns | app, llm, prompt and structured packages | Maintainability |
| Encapsulation | Private client fields and helper functions | Controlled access |
| DRY | Shared generation logic | Reduced duplication |
| Fail-Fast | Stop on request failure or retry exhaustion | Avoid unnecessary work |
| KISS | Native Go libraries and simple loops | Reduced complexity |
| Open/Closed Principle | Provider abstraction | Extensibility |

### Generator-Validator Architecture

The LLM generates a response.

Deterministic Go logic validates the response
and returns structured output or a validation error.

```mermaid
flowchart TD
    A["Step 1: Generator"]
    A --> B["Step 2: Generated Response"]
    B --> C["Step 3: Validator"]
    C --> D{"Step 4: Valid?"}

    D -->|Yes| E["Step 5A: Final Result"]
    D -->|No| F{"Step 5B: Retry Available?"}
    F -->|Yes| G["Step 6: Validation Feedback"]
    G --> A
    F -->|No| H["Return Error"]
```

### Feedback Loop

Validation errors and previous responses are
included in subsequent corrective prompts.

```go
"PreviousOutput":  previousOutput,
"ValidationError": validationError,
```

This provides explicit correction instructions.

### Bounded Retry Pattern

Corrective generation stops after a maximum
number of retries.

```go
const maxRepairRetries = 2
```

```go
for retry := 0; validationErr != nil &&
    retry < maxRepairRetries; retry++ {
    // Execute corrective generation and revalidate.
}
```

This prevents unlimited LLM execution.

### Validator Pattern Concept

Validation rules are maintained separately from
generation and application workflows.

```go
func ValidateComplaintResult(
    result ComplaintResult,
) error
```

### Defense in Depth

Multiple protection layers reduce reliance on a
single validation mechanism.

```mermaid
flowchart TD
    A["Step 1: Schema-Constrained Generation"]
    A --> B["Step 2: JSON Syntax Validation"]
    B --> C["Step 3: Structure Validation"]
    C --> D["Step 4: Business Validation"]
    D --> E["Step 5: Accept or Repair Within Retry Limit"]
```

### Data Transfer Object Pattern

DTOs transfer structured data between application
components.

```go
type ComplaintResult struct {
    Category   string `json:"category"`
    Department string `json:"department"`
}
```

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

Generated JSON is mapped to Go structs.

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

### Compositional Design

Corrective prompts are constructed from reusable
prompt components.

```go
const RepairTemplate = StructuredComplaintTemplate + `

Previous response:
{{.PreviousOutput}}

Validation error:
{{.ValidationError}}

Return only the corrected JSON object.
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

### Dependency Injection

The LLM client is supplied externally.

```go
func GenerateRepairedComplaintResult(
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

- Application: Coordinates use cases.
- TemplateEngine: Renders templates.
- BuildPrompt: Constructs shot-based prompts.
- BuildEngineeredPrompt: Constructs engineered prompts.
- ExecutePromptChain: Orchestrates sequential stages.
- generateChainStep: Executes one chain stage.
- generateComplaintResponse: Renders complaint prompts.
- generateFormattedResponse: Executes LLM requests.
- ParseComplaintResult: Deserializes JSON.
- ParseValidatedComplaintResult: Validates structure.
- ValidateComplaintResult: Enforces business rules.
- GenerateRepairedComplaintResult: Controls retries.
- generateRepairResponse: Builds and executes repair prompts.
- OllamaClient: Communicates with Ollama.

### Separation of Concerns

- app: Workflow orchestration and retry control.
- llm: LLM integration and request models.
- prompt: Prompt construction and rendering.
- structured: Domain objects, schema and validation.

### Encapsulation

OllamaClient uses private configuration fields.

```go
type OllamaClient struct {
    baseURL    string
    model      string
    httpClient *http.Client
}
```

Shared execution helpers are also unexported.

### DRY — Don't Repeat Yourself

Initial generation and corrective generation
reuse the same execution function.

```mermaid
classDiagram

    class OriginalGeneration {
        -generateComplaintResponse()
    }

    class CorrectiveGeneration {
        -generateRepairResponse()
    }

    class SharedGeneration {
        -generateFormattedResponse()
    }

    OriginalGeneration ..> SharedGeneration
    CorrectiveGeneration ..> SharedGeneration
```

### Fail-Fast Principle

LLM execution errors terminate the workflow
immediately.

Invalid generated outputs are retried only within
the explicitly configured repair budget.

### KISS — Keep It Simple

The project uses native Go libraries, reusable
functions and a simple bounded retry loop.

External orchestration and retry frameworks
are not required.

### Open/Closed Principle

Additional LLM providers can implement the Client
interface without modifying application workflows.

Current prompting modes and business validation
rules still require code changes when their
behavior changes.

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

Illustrative result:

```text
Category: FRAUD
Department: Fraud Operations
Validation: PASSED
```

## Run Automatic Output Repair Demo

```bash
go run . --repair
```

Illustrative successful result:

```text
Complaint: Someone used my credit card without permission.
Category: FRAUD
Department: Fraud Operations
Validation: PASSED
```

Illustrative failure result:

```text
validation failed after 3 attempts:
expected department: Fraud Operations
```

Actual model responses may vary.

A valid first response requires no corrective calls.

Mock-based tests verify the correction loop and
maximum retry count independently of live inference.

## Run Unit Tests

```bash
go test ./... -v
```

Expected total: 58 unit tests.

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

- Sequential LLM calls increase latency and token usage.
- Incorrect intermediate responses can affect later stages.
- JSON Schema does not guarantee semantic correctness.
- Project-specific Go validation is not a general-purpose
  JSON Schema validation implementation.
- Duplicate JSON property names are not explicitly rejected.
- Schema constraints and business rules must remain consistent.
- Corrective prompting does not guarantee successful repair.
- Maximum repair retries are fixed at two.
- Network and provider failures are not automatically retried.
- Comprehensive prompt injection protection is not implemented.
- Routing is an informational recommendation only.
- Autonomous agent execution is not implemented.

## Project Roadmap

| Version | Milestone | Status |
|---|---|---|
| V1.0 | Golang Project Foundation | Completed |
| V1.1 | Ollama LLM Client and Generation Parameters | Completed |
| V1.2 | Prompt Templates and Variable Injection | Completed |
| V1.3 | Zero-Shot, One-Shot and Few-Shot Prompting | Completed |
| V1.4 | Role, Instruction and Context Engineering | Completed |
| V1.5 | Prompt Composition and Chaining | Completed |
| V1.6 | Structured JSON Output | Completed |
| V1.7 | JSON Schema and Go Struct Validation | Completed |
| V1.8 | Automatic Output Repair and Retry | In Progress |
| V1.9 | Prompt Registry and Version Management | Pending |
| V1.10 | Prompt Security and Guardrails | Pending |
| V1.11 | Prompt Evaluation and Benchmarking | Pending |
| V2.0 | REST API and Integrated UI | Pending |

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
