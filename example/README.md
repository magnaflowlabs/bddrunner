# BDD Runner Examples

This directory contains practical examples demonstrating BDD Runner's capabilities.

## Examples Overview

### 1. basic_example.yaml
Demonstrates basic BDD Runner functionality:
- Variable setup and management
- HTTP API calls
- WebSocket connections
- Basic assertions and logging

**Key Features:**
- Global variables definition
- HTTP POST request with JSON body
- WebSocket connection and API calls
- Response validation

### 2. macro_example.yaml
Shows how to use macros for reusable test components:
- Admin authentication macro
- User creation macro
- Profile update macro
- Nested macro calls

**Key Features:**
- Macro definition with parameters
- Parameter substitution using `${param_name}`
- Reusable authentication flow
- Complex business logic encapsulation

### 3. inline_functions_example.yaml
Shows various inline functions available:
- Time and ID generation functions
- String manipulation and encoding
- Hash functions (MD5, SHA256, HMAC)
- JSON encoding/decoding

**Key Features:**
- UUID generation (`uuid_v4()`)
- Timestamp functions (`now_ms()`, `now_ts()`)
- Base64 encoding/decoding
- Hash generation and verification

## Running Examples

```bash
# Run basic example
go run main.go -config example/basic_example.yaml

# Run macro example
go run main.go -config example/macro_example.yaml

# Run inline functions example
go run main.go -config example/inline_functions_example.yaml

# Run with debug mode
go run main.go -config example/basic_example.yaml -debug

# Run specific scenarios
go run main.go -config example/macro_example.yaml -scenarios "user_management_test"
```

## Best Practices Demonstrated

1. **Variable Management**: Use global variables for configuration
2. **Macro Usage**: Encapsulate reusable logic in macros
3. **Error Handling**: Use conditional steps for error scenarios
4. **Function Usage**: Leverage inline functions for data generation
5. **Assertions**: Always verify expected outcomes
6. **Logging**: Provide meaningful log messages for debugging

## Customization

These examples can be customized for your specific needs:

1. **Update URLs**: Change `api_url` and `ws_url` variables
2. **Modify Data**: Adjust test data in variables section
3. **Add Scenarios**: Create new scenarios for your test cases
4. **Extend Macros**: Add more macros for common operations
5. **Custom Functions**: Implement additional inline functions as needed
