# Test Suite Documentation

## Expression Expansion Rule Tests

This directory contains various test configurations to verify BDD Runner's expression expansion rules.

### Core Principles
- **All fields are quoted** - Eliminate ambiguity
- **Type distinction through expr expansion**:
  - `"ws"` → Variable reference, expanded to `WebSocketConnection` object
  - `'"auth_login"'` → String literal, expanded to `"auth_login"`
  - `"username"` → Variable reference, expanded to variable value

### Reserved Fields
The following fields are not processed by expr, using original values directly:
- `given`, `when`, `then` - BDD step types
- `key`, `name` - Variable names
- `out_var` - Output variable names

### Test Files Description

#### 1. basic_expr_test.yaml
Basic expression functionality test:
- Variable setting test
- Expression evaluation test
- Simple assertion test

#### 2. condition_message_expand_test.yaml
Test condition and message field expansion:
- Variable reference in conditions
- Variable reference in messages
- Mixed expression tests

#### 3. function_call_test.yaml
Test inline function calls:
- Time functions (now_ms)
- String functions
- Basic function evaluation

#### 4. test_basic_steps.yaml
Test basic BDD steps:
- set_var step
- sleep_ms step
- log step

#### 5. test_control_flow.yaml
Test control flow steps:
- if conditional logic
- Nested conditions
- else branches

#### 6. test_inline_functions.yaml
Test inline functions:
- Random string generation
- Time functions
- Encoding/decoding functions
- Hash functions

#### 7. test_macro_system.yaml
Test macro system:
- Macro definition and call
- Parameter passing
- Nested macro calls

#### 8. ws_api_test.yaml
Test WebSocket API calls:
- WebSocket connection
- API method calls
- Response handling

### Running Tests

```bash
# Run all expression expansion tests
cd bddrunner
go run main.go -config testdata/basic_expr_test.yaml

# Run specific test
go run main.go -config testdata/test_control_flow.yaml

# Run with debug mode
go run main.go -config testdata/ws_api_test.yaml -debug
```

### Test Principles

1. **Consistency** - All fields are quoted, expanded through expr
2. **Simplicity** - Users only need to understand expr syntax
3. **Learnability** - No need to remember which fields are special
4. **Flexibility** - Support complex expressions and function calls