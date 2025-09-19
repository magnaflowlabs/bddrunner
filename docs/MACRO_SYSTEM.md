# Macro System Design

## Overview

The macro system in BDD Runner provides reusable test components through recursive expansion at the configuration stage. Macros eliminate code duplication and enable complex test scenarios to be built from simple, composable parts.

## Core Principles

### 1. Configuration-Time Expansion
- All macro expansion occurs during configuration loading
- No macro concepts exist at runtime
- Expanded steps are treated as regular scenario steps

### 2. Recursive Expansion
- Macros can call other macros
- Child macros are expanded before parent macros
- Parameter substitution happens after expansion

### 3. Parameter Substitution
- Uses `${param_name}` syntax for parameter references
- Strict parameter count validation
- Type-safe parameter passing

## Macro Definition

### Basic Structure
```yaml
macros:
  macro_name:
    params: ["param1", "param2", "param3"]
    steps:
      - given: "set_var"
        key: "variable_name"
        value: "${param1}"
      - when: "http_api"
        url: api_url + "/endpoint"
        method: '"POST"'
        body_obj:
          data: "${param2}"
```

### Parameter Declaration
```yaml
macros:
  create_user:
    params: ["username", "email", "password"]
    steps:
      # Macro steps here
```

### Parameter Usage
```yaml
macros:
  create_user:
    params: ["username", "email", "password"]
    steps:
      - given: "set_var"
        key: "user_name"
        value: "${username}"    # Parameter substitution
      - given: "http_api"
        url: api_url + "/users"
        method: '"POST"'
        body_obj:
          username: "${username}"
          email: "${email}"
          password: "${password}"
```

## Macro Calls

### Basic Call Syntax
```yaml
- call: "macro_name"
  args: ["value1", "value2", "value3"]
```

### Call with String Literals
```yaml
- call: "create_user"
  args: ['"john_doe"', '"john@example.com"', '"password123"']
```

### Call with Variable References
```yaml
- call: "create_user"
  args: [user_name, user_email, user_password]
```

### Call with Mixed Arguments
```yaml
- call: "update_profile"
  args: [user_id, '"John Doe"', '"Senior Developer"']
```

## Expansion Process

### 1. Recursive Expansion
```
Original Steps:
- call: "macro_a"
- call: "macro_b"

Expansion Process:
1. Expand macro_a steps
2. Expand macro_b steps
3. Replace macro calls with expanded steps
```

### 2. Parameter Substitution
```
Macro Definition:
- given: "set_var"
  key: "user_name"
  value: "${username}"

Macro Call:
- call: "set_user"
  args: ['"john"']

After Substitution:
- given: "set_var"
  key: "user_name"
  value: "john"
```

### 3. Nested Macro Expansion
```yaml
macros:
  setup_user:
    params: ["name", "age"]
    steps:
      - call: "set_user_info"
        args: ["${name}", "${age}"]
      - call: "set_user_status"
        args: ['"active"']

  set_user_info:
    params: ["name", "age"]
    steps:
      - given: "set_var"
        key: "user_name"
        value: "${name}"
      - given: "set_var"
        key: "user_age"
        value: "${age}"

  set_user_status:
    params: ["status"]
    steps:
      - given: "set_var"
        key: "user_status"
        value: "${status}"
```

## Advanced Features

### Dynamic Variable Names
```yaml
macros:
  set_dynamic_var:
    params: ["var_name", "var_value"]
    steps:
      - given: "set_var"
        name: "${var_name}"    # Dynamic variable name
        value: "${var_value}"
```

### Conditional Macro Calls
```yaml
macros:
  conditional_setup:
    params: ["user_type"]
    steps:
      - call: "setup_" + "${user_type}"  # Dynamic macro name
        args: ['"default"']
```

### Macro Composition
```yaml
macros:
  complete_user_setup:
    params: ["username", "email", "role"]
    steps:
      - call: "create_user"
        args: ["${username}", "${email}"]
      - call: "assign_role"
        args: ["${username}", "${role}"]
      - call: "send_welcome_email"
        args: ["${email}"]
```

## Error Handling

### Parameter Count Mismatch
```yaml
# Macro expects 2 parameters
macros:
  test_macro:
    params: ["param1", "param2"]
    steps: []

# Call provides 3 parameters - ERROR
- call: "test_macro"
  args: ["a", "b", "c"]
```

### Undefined Macro
```yaml
# Call to non-existent macro - ERROR
- call: "undefined_macro"
  args: ["value"]
```

### Circular Dependencies
```yaml
# Macro A calls Macro B, Macro B calls Macro A - ERROR
macros:
  macro_a:
    steps:
      - call: "macro_b"
        args: ['"test"']
  
  macro_b:
    steps:
      - call: "macro_a"
        args: ['"test"']
```

## Best Practices

### 1. Single Responsibility
```yaml
# Good - focused macro
macros:
  login_user:
    params: ["username", "password"]
    steps:
      - given: "ws_api"
        conn: "ws"
        method: '"auth_login"'
        params:
          username: "${username}"
          password: "${password}"
        out_var: "login_result"

# Avoid - doing too much
macros:
  complete_setup:
    params: ["username", "password", "email", "role"]
    steps:
      # Too many responsibilities
```

### 2. Meaningful Parameter Names
```yaml
# Good - descriptive parameters
macros:
  create_user:
    params: ["username", "email", "password"]
    steps: []

# Avoid - unclear parameters
macros:
  create_user:
    params: ["a", "b", "c"]
    steps: []
```

### 3. Consistent Parameter Order
```yaml
# Good - consistent order
macros:
  update_user:
    params: ["user_id", "username", "email"]
    steps: []

macros:
  delete_user:
    params: ["user_id", "reason"]
    steps: []
```

### 4. Error Handling in Macros
```yaml
macros:
  safe_api_call:
    params: ["url", "method", "data"]
    steps:
      - given: "http_api"
        url: "${url}"
        method: "${method}"
        body_obj: "${data}"
        out_var: "api_result"
      - given: "expect"
        condition: "api_result.status >= 200 && api_result.status < 300"
        message: '"API call failed: " + api_result.message'
```

## Common Patterns

### 1. Setup Macros
```yaml
macros:
  setup_test_environment:
    steps:
      - given: "set_var"
        key: "test_id"
        value: "uuid_v4()"
      - given: "set_var"
        key: "test_timestamp"
        value: "now_ms()"
```

### 2. Assertion Macros
```yaml
macros:
  assert_success:
    params: ["result_var"]
    steps:
      - then: "expect"
        condition: "${result_var}.code == 200"
        message: '"Operation failed: " + ${result_var}.message'
```

### 3. API Call Macros
```yaml
macros:
  api_get:
    params: ["endpoint", "result_var"]
    steps:
      - given: "http_api"
        url: api_url + "/" + "${endpoint}"
        method: '"GET"'
        out_var: "${result_var}"
```

### 4. Data Generation Macros
```yaml
macros:
  generate_test_user:
    params: ["user_type"]
    steps:
      - given: "set_var"
        key: "test_username"
        value: "${user_type}" + "_" + "random_string(8)"
      - given: "set_var"
        key: "test_email"
        value: "test_username" + "@example.com"
```

## Integration with Import System

### Macro Libraries
```yaml
# macros_presets.yaml
macros:
  common_login:
    params: ["username", "password"]
    steps:
      # Common login logic

# main_test.yaml
imports:
  - macros_presets.yaml

scenarios:
  - name: "test_scenario"
    steps:
      - call: "common_login"
        args: ['"admin"', '"password"']
```

### Macro Override
```yaml
# Imported macro
macros:
  common_login:
    params: ["username", "password"]
    steps:
      # Basic login

# Local override
macros:
  common_login:
    params: ["username", "password"]
    steps:
      # Enhanced login with additional steps
```

## Performance Considerations

### Expansion Efficiency
- Macros are expanded once during configuration loading
- No runtime macro overhead
- Expanded steps are cached

### Memory Usage
- Minimal memory footprint for macro definitions
- Expanded steps replace original macro calls
- No deep copying of large parameter values

## Debugging Macros

### Debug Mode
```bash
./bddrunner -config test.yaml -debug
```

### Macro Expansion Logging
```
[MACRO] Processing macro call: create_user with 3 args
[MACRO] Macro create_user has 5 steps, expanding recursively
[MACRO] Macro create_user expanded to 5 steps, now substituting parameters
```

### Parameter Substitution Logging
```
[MACRO] Substituting parameter username: "john_doe"
[MACRO] Substituting parameter email: "john@example.com"
[MACRO] Substituting parameter password: "password123"
```

The macro system provides powerful abstraction capabilities while maintaining simplicity and performance. It enables complex test scenarios to be built from reusable, composable components.
