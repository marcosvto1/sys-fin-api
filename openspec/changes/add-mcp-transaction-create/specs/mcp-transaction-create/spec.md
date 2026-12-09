## ADDED Requirements

### Requirement: MCP MUST expose transaction creation capability
The system MUST provide an MCP operation that allows authorized clients to create a transaction using the same business flow used by the HTTP API.

#### Scenario: Create transaction through MCP with valid payload
- **WHEN** an authorized MCP client sends a valid transaction creation payload
- **THEN** the system MUST create the transaction through the transaction creation use case and return a successful response with the created transaction data

### Requirement: MCP MUST enforce input validation for transaction creation
The MCP transaction creation operation MUST validate required fields and data formats, including transaction date format and identifiers, before invoking business logic.

#### Scenario: Reject invalid input payload
- **WHEN** an MCP client sends an invalid payload for transaction creation
- **THEN** the system MUST reject the request and return a structured validation error response

### Requirement: MCP MUST return standardized error semantics
The MCP transaction creation operation MUST map business and infrastructure failures into a stable, structured error format aligned with existing project error contexts.

#### Scenario: Repository failure during transaction creation
- **WHEN** transaction persistence fails while handling an MCP transaction creation request
- **THEN** the system MUST return a structured error containing mapped context and message without exposing sensitive internal details

### Requirement: MCP integration MUST preserve layered architecture boundaries
The MCP adapter MUST only orchestrate transport concerns and MUST delegate business rules to use cases and persistence to repositories.

#### Scenario: MCP request processing path
- **WHEN** a transaction creation request is handled through MCP
- **THEN** the execution path MUST follow adapter -> use case -> repository -> database without embedding business rules in the adapter layer
