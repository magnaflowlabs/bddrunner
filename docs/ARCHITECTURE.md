# BDD Runner Architecture

## Overview

BDD Runner is a lightweight, configuration-driven testing engine that implements Behavior-Driven Development (BDD) principles. It focuses on "zero business coupling, pure configuration-driven" testing with powerful expression evaluation and macro systems.

## Core Design Principles

### 1. Zero Business Coupling
- HTTP APIs use only generic fields: `status`, `headers`, `body`, `body_raw`
- WebSocket APIs have no field restrictions - completely customizable
- No hardcoded business logic in the engine
- All business behavior driven by configuration

### 2. Pure Configuration-Driven
- All test logic defined in YAML configuration files
- No code changes required for new test scenarios
- Macros provide reusable components
- Expression system enables dynamic behavior

### 3. BDD Compliance
- Strict Given / When / Then structure
- Exactly one `when` step per scenario
- Order must be Given → When → Then
- Validation occurs after macro expansion

## System Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Configuration │    │   Expression    │    │   Execution     │
│   Loading       │───▶│   Evaluation    │───▶│   Engine        │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Import        │    │   Macro         │    │   Transport     │
│   System        │    │   Expansion     │    │   Layer         │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## Component Overview

### 1. Configuration System (`config.go`)
- **YAML Parsing**: Custom unmarshaling for Given/When/Then/Call steps
- **Import Processing**: Recursive import resolution with cycle detection
- **Validation**: Structure validation and error reporting
- **Variable Conversion**: Type-safe global variable processing

### 2. Expression System (`expr.go`)
- **Expr Library Integration**: Uses `github.com/expr-lang/expr`
- **Environment Building**: Combines global vars, local vars, and functions
- **Type Conversion**: Handles `map[interface{}]interface{}` to `map[string]interface{}`
- **Error Handling**: Detailed error reporting with context

### 3. Macro System (`macro_expander.go`)
- **Recursive Expansion**: Expands macros at configuration stage
- **Parameter Substitution**: `${param_name}` syntax replacement
- **Nested Macros**: Supports macro calls within macros
- **Validation**: Parameter count and type validation

### 4. Execution Engine (`engine.go`)
- **Concurrent Execution**: Multiple scenarios run in parallel
- **Step Registry**: Dynamic step registration and lookup
- **Context Management**: Variable scope and state management
- **Error Handling**: Graceful failure with detailed reporting

### 5. Transport Layer
- **HTTP Transport** (`transport_http.go`): REST API calls with optional signing
- **WebSocket Transport** (`transport_ws.go`): Real-time communication
- **API Signing** (`api_sign.go`): Ed25519 signature implementation

### 6. Built-in Steps (`steps.go`, `control.go`)
- **Common Steps**: `set_var`, `log`, `sleep_ms`
- **Control Flow**: `if`, `fail`, `skip`
- **Assertions**: `expect` with custom error messages

### 7. Inline Functions (`functions.go`)
- **Time Functions**: `now_ms()`, `now_ts()`, `uuid_v4()`
- **String Functions**: `random_string()`, `base64_encode()`, `json_encode()`
- **Hash Functions**: `md5_hash()`, `sha256_hash()`, `hmac_sha256()`
- **Passkey Functions**: WebAuthn/FIDO2 support

## Data Flow

### 1. Configuration Loading
```
YAML File → Parse → Validate → Process Imports → Expand Macros → Ready for Execution
```

### 2. Scenario Execution
```
Scenario → Filter Steps → Expand Expressions → Execute Steps → Collect Results
```

### 3. Step Execution
```
Step → Expand Parameters → Lookup Handler → Execute → Update Context
```

## Expression Evaluation

### Reserved Fields (Not Processed by Expr)
- `given`, `when`, `then` - BDD step types
- `key`, `out_var` - Variable names

### Non-Reserved Fields (Processed by Expr)
- `name` - Supports dynamic variable names
- `value`, `condition`, `message` - All other fields

### Variable References
```yaml
# Variable reference (no quotes)
value: "user_name"           # References variable user_name

# String literal (with quotes)
value: '"hello world"'       # String literal

# Complex expression
condition: "user_age > 18 && user_status == 'active'"
```

## Macro System Design

### Parameter Substitution
```yaml
macros:
  create_user:
    params: ["username", "email"]
    steps:
      - given: "set_var"
        key: "user_name"
        value: "${username}"  # Parameter substitution
```

### Macro Call
```yaml
- call: "create_user"
  args: ['"john"', '"john@example.com"']
```

### Expansion Process
1. **Recursive Expansion**: Expand child macros first
2. **Parameter Replacement**: Replace `${param_name}` with actual values
3. **Step Integration**: Insert expanded steps into parent scenario

## Error Handling Strategy

### Configuration Errors
- YAML syntax errors with line numbers
- Missing required fields
- Invalid macro parameters
- Circular import detection

### Runtime Errors
- Expression compilation failures
- Network timeouts
- Assertion failures
- Step execution errors

### Error Reporting
- Detailed error messages with context
- HTML test reports
- Debug mode for troubleshooting
- Graceful failure handling

## Performance Considerations

### Concurrent Execution
- Multiple scenarios run in parallel (max 3 concurrent)
- Independent variable contexts
- Shared global variables (read-only)

### Memory Management
- Efficient variable storage
- Garbage collection friendly
- Minimal memory footprint

### Network Optimization
- Connection pooling for HTTP
- WebSocket message buffering
- Configurable timeouts

## Extensibility

### Adding New Steps
1. Implement step function
2. Register in step registry
3. Add to built-in steps

### Adding New Functions
1. Implement function in `functions.go`
2. Add to `getAllInlineFunctions()`
3. Update documentation

### Custom Transports
1. Implement transport interface
2. Register in engine
3. Add step handlers

## Security Considerations

### API Signing
- Ed25519 signature algorithm
- SHA256 + Base64 encoding
- StringToSign construction
- X-Signature header injection

### Input Validation
- Expression compilation validation
- Parameter type checking
- Macro parameter validation
- YAML structure validation

### Network Security
- HTTPS/WSS support
- Configurable timeouts
- Connection validation
- Error message sanitization
