# Expression System Design

## Overview

BDD Runner uses the [expr](https://github.com/expr-lang/expr) library for powerful expression evaluation. The expression system provides dynamic behavior through variable references, function calls, and complex expressions.

## Core Principles

### 1. Unified Expression Evaluation
All fields (except reserved ones) are processed through the expr library, providing consistent behavior across the system.

### 2. Type-Safe Evaluation
The system handles type conversion and validation, ensuring expressions evaluate to the correct types.

### 3. Environment Isolation
Each scenario has its own expression environment, combining global variables, local variables, and inline functions.

## Field Processing Rules

### Reserved Fields (Not Processed by Expr)
These fields are used directly without expression evaluation:

- `given`, `when`, `then` - BDD step types
- `key`, `out_var` - Variable names for set_var and output variables

### Non-Reserved Fields (Processed by Expr)
All other fields are processed through expression evaluation:

- `name` - Variable names (supports dynamic naming)
- `value` - Values for set_var, function parameters
- `condition` - Boolean expressions for expect and if steps
- `message` - String expressions for log and error messages
- `url`, `method` - HTTP/WebSocket parameters
- `params` - API parameters and request bodies

## Expression Syntax

### Variable References
```yaml
# Reference global or local variables (no quotes)
value: "user_name"           # References variable user_name
value: "user_age"            # References variable user_age
condition: "user_age > 18"   # Boolean expression
```

### String Literals
```yaml
# String literals must be quoted
value: '"hello world"'       # String literal
method: '"POST"'             # HTTP method string
message: '"User created"'    # Log message
```

### Complex Expressions
```yaml
# Arithmetic operations
value: "user_age + 1"        # Increment age
value: "price * 1.1"        # Add 10% tax

# String concatenation
message: '"User: " + user_name + " is " + string(user_age) + " years old"'

# Boolean logic
condition: "user_age > 18 && user_status == 'active'"
condition: "contains(permissions, 'admin') || user_role == 'superuser'"

# Array operations
condition: "len(user_list) > 0"
value: "user_list[0]"       # First user
```

### Function Calls
```yaml
# Time functions
value: "now_ms()"           # Current timestamp in milliseconds
value: "now_ts()"           # Current timestamp in seconds

# ID generation
value: "uuid_v4()"          # Generate UUID v4

# String functions
value: "random_string(10)"  # Generate 10-character random string
value: "base64_encode('hello')"  # Base64 encoding

# Hash functions
value: "sha256_hash('password')"  # SHA256 hash
value: "hmac_sha256('data', 'key')"  # HMAC-SHA256

# JSON functions
value: "json_encode({name: 'John', age: 30})"  # JSON encoding
value: "json_decode('{"name":"John"}')"        # JSON decoding
```

## Environment Building

The expression environment is built by combining:

### 1. Global Variables
```yaml
vars:
  api_url: "https://api.example.com"
  timeout: 30
  debug_mode: true
```

### 2. Local Variables
Variables set during scenario execution:
```yaml
- given: "set_var"
  key: "user_id"
  value: "uuid_v4()"
```

### 3. Inline Functions
All built-in functions are available in expressions:
```yaml
value: "now_ms()"           # Time function
value: "base64_encode('data')"  # Encoding function
```

## Type System

### Supported Types
- **String**: `"hello world"`
- **Number**: `123`, `45.67`
- **Boolean**: `true`, `false`
- **Null**: `nil`
- **Array**: `[1, 2, 3]`
- **Object**: `{key: "value"}`

### Type Conversion
The system automatically handles type conversions:

```yaml
# String to number
value: "string(user_age)"   # Convert number to string
value: "int('123')"         # Convert string to int

# Object access
value: "response.data.user_id"  # Access nested object
value: "user_list[0].name"      # Access array element
```

## Error Handling

### Compilation Errors
```yaml
# Invalid syntax
condition: "user_age >"     # Missing right operand
value: "unknown_function()"  # Undefined function
```

### Runtime Errors
```yaml
# Type errors
value: "user_age + 'years'"  # String + number
condition: "user_name > 18"  # String > number

# Variable errors
value: "undefined_var"       # Undefined variable
```

### Error Reporting
Errors include detailed context:
```
❌ Expression compilation failed: unknown name user_age (1:1)
 | user_age > 18
 | ^
```

## Performance Considerations

### Expression Caching
- Expressions are compiled once and reused
- Environment is built efficiently
- Minimal memory allocation

### Variable Lookup
- Local variables override global variables
- Fast hash map lookup
- No deep copying of large objects

## Best Practices

### 1. Use Appropriate Quotes
```yaml
# Correct
value: "user_name"          # Variable reference
value: '"hello"'            # String literal

# Incorrect
value: "user_name"          # Should be variable reference
value: "hello"              # Should be string literal
```

### 2. Handle Type Conversions
```yaml
# Convert types explicitly
message: '"User age: " + string(user_age)'
condition: "len(user_list) > 0"
```

### 3. Use Functions Appropriately
```yaml
# Good - function calls
value: "uuid_v4()"
value: "now_ms()"

# Avoid - complex expressions in simple cases
value: "user_name + '_' + string(user_id)"  # Consider using set_var
```

### 4. Error Handling
```yaml
# Provide meaningful error messages
- then: "expect"
  condition: "response.status == 200"
  message: '"API call failed: " + response.message'
```

## Advanced Features

### Dynamic Variable Names
```yaml
# Using name field for dynamic variable names
- given: "set_var"
  name: "user_" + user_type + "_id"  # Dynamic variable name
  value: "uuid_v4()"
```

### Complex Object Manipulation
```yaml
# Working with complex objects
value: "json_encode({user: user_name, timestamp: now_ms()})"
condition: "response.data.users[0].status == 'active'"
```

### Conditional Expressions
```yaml
# Ternary-like expressions
value: "user_age >= 18 ? 'adult' : 'minor'"
condition: "user_role == 'admin' ? true : false"
```

## Integration with Steps

### HTTP API Steps
```yaml
- when: "http_api"
  url: api_url + "/users/" + user_id  # Dynamic URL
  method: '"POST"'
  body_obj:
    username: user_name               # Variable reference
    timestamp: now_ms()               # Function call
```

### WebSocket API Steps
```yaml
- given: "ws_api"
  conn: "ws"
  method: '"auth_login"'
  params:
    username: user_name               # Variable reference
    password: password_hash           # Variable reference
```

### Control Flow Steps
```yaml
- then: "if"
  condition: "user_role == 'admin' && user_status == 'active'"
  then_steps:
    - then: "set_var"
      key: "permissions"
      value: '"full_access"'
```

This expression system provides the foundation for dynamic, flexible test scenarios while maintaining type safety and performance.
