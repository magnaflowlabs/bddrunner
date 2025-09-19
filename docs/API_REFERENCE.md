# API Reference

## Configuration Structure

### Top-Level Configuration
```yaml
imports:                    # Optional: Import external files
  - macros_presets.yaml
  - common_variables.yaml

vars:                       # Optional: Global variables
  api_url: "https://api.example.com"
  timeout: 30

macros:                     # Optional: Macro definitions
  macro_name:
    params: ["param1", "param2"]
    steps: []

scenarios:                  # Required: Test scenarios
  - name: "scenario_name"
    steps: []

report:                      # Optional: Report configuration
  output_dir: "./reports"
  format: "html"
  include_logs: true
```

## Built-in Steps

### Setup Steps (Given)

#### set_var
Set a variable in the scenario context.

**Parameters:**
- `key` (string): Variable name (reserved field)
- `name` (string): Alternative variable name (reserved field)
- `value` (any): Variable value (processed by expr)

**Example:**
```yaml
- given: "set_var"
  key: "user_id"
  value: "uuid_v4()"

- given: "set_var"
  name: "dynamic_var_" + user_type
  value: "random_string(10)"
```

#### http_server
Start an HTTP server for receiving callbacks.

**Parameters:**
- `listen` (string): Server listen address
- `port` (number): Server port

**Example:**
```yaml
- given: "http_server"
  listen: "localhost"
  port: 8080
```

#### ws_connect
Establish a WebSocket connection.

**Parameters:**
- `url` (string): WebSocket URL (processed by expr)
- `out_var` (string): Output variable name (reserved field)

**Example:**
```yaml
- given: "ws_connect"
  url: ws_url
  out_var: "ws"
```

### Operation Steps (Given/When)

#### http_api
Make an HTTP API call.

**Parameters:**
- `url` (string): API URL (processed by expr)
- `method` (string): HTTP method (processed by expr)
- `headers` (object): Request headers (processed by expr)
- `body_obj` (object): Request body as object (processed by expr)
- `params` (object): Alternative request body (processed by expr)
- `sign` (object): Optional API signing configuration
- `timeout` (string): Request timeout
- `out_var` (string): Output variable name (reserved field)

**Sign Configuration:**
```yaml
sign:
  use: "api_sign"
  merchant_id: "merchant_id"
  private_key: "private_key"
```

**Example:**
```yaml
- when: "http_api"
  url: api_url + "/users"
  method: '"POST"'
  headers:
    Content-Type: '"application/json"'
    Authorization: '"Bearer " + token'
  body_obj:
    username: user_name
    email: user_email
  out_var: "create_result"
```

#### ws_api
Make a WebSocket API call.

**Parameters:**
- `conn` (string): WebSocket connection variable (processed by expr)
- `method` (string): API method name (processed by expr)
- `params` (object): Request parameters (processed by expr)
- `timeout` (string): Request timeout
- `out_var` (string): Output variable name (reserved field)

**Example:**
```yaml
- given: "ws_api"
  conn: "ws"
  method: '"auth_login"'
  params:
    username: user_name
    password: user_password
  out_var: "login_result"
```

#### wait_push
Wait for a WebSocket push message.

**Parameters:**
- `conn` (string): WebSocket connection variable (processed by expr)
- `timeout` (string): Wait timeout
- `out_var` (string): Output variable name (reserved field)

**Example:**
```yaml
- when: "wait_push"
  conn: "ws"
  timeout: "10s"
  out_var: "push_message"
```

#### wait_callback
Wait for an HTTP callback.

**Parameters:**
- `server` (string): HTTP server variable (processed by expr)
- `timeout` (string): Wait timeout
- `out_var` (string): Output variable name (reserved field)

**Example:**
```yaml
- when: "wait_callback"
  server: "http_server"
  timeout: "30s"
  out_var: "callback_data"
```

### Common Steps (Given/When/Then)

#### sleep_ms
Sleep for a specified number of milliseconds.

**Parameters:**
- `ms` (number): Milliseconds to sleep

**Example:**
```yaml
- when: "sleep_ms"
  ms: 100
```

#### log
Log a message with variable expansion.

**Parameters:**
- `message` (string): Log message (processed by expr)

**Example:**
```yaml
- then: "log"
  message: '"User created: " + user_name + " with ID: " + user_id'
```

### Assertion Steps (Then)

#### expect
Assert a condition with optional custom error message.

**Parameters:**
- `condition` (string): Boolean expression (processed by expr)
- `message` (string): Custom error message (processed by expr)

**Example:**
```yaml
- then: "expect"
  condition: "response.status == 200"
  message: '"API call failed: " + response.message'
```

#### if
Conditional execution with then/else branches.

**Parameters:**
- `condition` (string): Boolean expression (processed by expr)
- `then_steps` (array): Steps to execute if condition is true
- `else_steps` (array): Optional steps to execute if condition is false

**Example:**
```yaml
- then: "if"
  condition: "user_role == 'admin'"
  then_steps:
    - then: "set_var"
      key: "permissions"
      value: '"full_access"'
  else_steps:
    - then: "set_var"
      key: "permissions"
      value: '"limited_access"'
```

#### fail
Force scenario failure.

**Parameters:**
- `message` (string): Optional failure message (processed by expr)

**Example:**
```yaml
- then: "fail"
  message: '"Test failed: " + error_message'
```

#### skip
Skip scenario execution.

**Parameters:**
- `message` (string): Optional skip message (processed by expr)

**Example:**
```yaml
- then: "skip"
  message: '"Skipping test: " + skip_reason'
```

## Inline Functions

### Time Functions

#### now_ms()
Returns current timestamp in milliseconds.

**Returns:** `number`

**Example:**
```yaml
value: "now_ms()"
```

#### now_ts()
Returns current timestamp in seconds.

**Returns:** `number`

**Example:**
```yaml
value: "now_ts()"
```

### ID Functions

#### uuid_v4()
Generates a UUID v4.

**Returns:** `string`

**Example:**
```yaml
value: "uuid_v4()"
```

### String Functions

#### random_string(length)
Generates a random string of specified length.

**Parameters:**
- `length` (number): String length

**Returns:** `string`

**Example:**
```yaml
value: "random_string(10)"
```

#### base64_encode(text)
Encodes text to Base64.

**Parameters:**
- `text` (string): Text to encode

**Returns:** `string`

**Example:**
```yaml
value: "base64_encode('hello world')"
```

#### base64_decode(text)
Decodes Base64 text.

**Parameters:**
- `text` (string): Base64 text to decode

**Returns:** `string`

**Example:**
```yaml
value: "base64_decode('aGVsbG8gd29ybGQ=')"
```

#### json_encode(obj)
Encodes object to JSON string.

**Parameters:**
- `obj` (object): Object to encode

**Returns:** `string`

**Example:**
```yaml
value: "json_encode({name: 'John', age: 30})"
```

#### json_decode(json)
Decodes JSON string to object.

**Parameters:**
- `json` (string): JSON string to decode

**Returns:** `object`

**Example:**
```yaml
value: "json_decode('{"name":"John","age":30}')"
```

### Hash Functions

#### md5_hash(text)
Generates MD5 hash of text.

**Parameters:**
- `text` (string): Text to hash

**Returns:** `string`

**Example:**
```yaml
value: "md5_hash('password')"
```

#### sha256_hash(text)
Generates SHA256 hash of text.

**Parameters:**
- `text` (string): Text to hash

**Returns:** `string`

**Example:**
```yaml
value: "sha256_hash('password')"
```

#### hmac_sha256(text, key)
Generates HMAC-SHA256 hash.

**Parameters:**
- `text` (string): Text to hash
- `key` (string): HMAC key

**Returns:** `string`

**Example:**
```yaml
value: "hmac_sha256('data', 'secret_key')"
```

### Passkey Functions (WebAuthn)

#### passkey_generate_keypair()
Generates Ed25519 keypair for WebAuthn.

**Returns:** `object` with `public_key`, `private_key`, `credential_id`

**Example:**
```yaml
value: "passkey_generate_keypair()"
```

#### passkey_client_data(challenge, origin, crossOrigin)
Generates WebAuthn client data.

**Parameters:**
- `challenge` (string): Challenge string
- `origin` (string): Origin URL
- `crossOrigin` (boolean): Cross-origin flag

**Returns:** `string`

**Example:**
```yaml
value: "passkey_client_data(challenge, 'https://example.com', false)"
```

#### passkey_authenticator_data(rp_id)
Generates WebAuthn authenticator data.

**Parameters:**
- `rp_id` (string): Relying party ID

**Returns:** `string`

**Example:**
```yaml
value: "passkey_authenticator_data('example.com')"
```

#### passkey_signature(challenge, private_key, origin, crossOrigin, rp_id)
Generates WebAuthn signature.

**Parameters:**
- `challenge` (string): Challenge string
- `private_key` (string): Private key
- `origin` (string): Origin URL
- `crossOrigin` (boolean): Cross-origin flag
- `rp_id` (string): Relying party ID

**Returns:** `string`

**Example:**
```yaml
value: "passkey_signature(challenge, private_key, 'https://example.com', false, 'example.com')"
```

#### passkey_attestation_object(public_key, auth_data)
Generates WebAuthn attestation object.

**Parameters:**
- `public_key` (string): Public key
- `auth_data` (string): Authenticator data

**Returns:** `string`

**Example:**
```yaml
value: "passkey_attestation_object(public_key, auth_data)"
```

## Macro System

### Macro Definition
```yaml
macros:
  macro_name:
    params: ["param1", "param2"]
    steps:
      - given: "set_var"
        key: "variable"
        value: "${param1}"
```

### Macro Call
```yaml
- call: "macro_name"
  args: ["value1", "value2"]
```

### Parameter Substitution
Use `${param_name}` syntax in macro steps:
```yaml
macros:
  create_user:
    params: ["username", "email"]
    steps:
      - given: "set_var"
        key: "user_name"
        value: "${username}"
      - given: "http_api"
        url: api_url + "/users"
        method: '"POST"'
        body_obj:
          username: "${username}"
          email: "${email}"
```

## Import System

### Import Declaration
```yaml
imports:
  - macros_presets.yaml
  - common_variables.yaml
  - auth_macros.yaml
```

### Import Resolution
- Imports are resolved relative to the current file
- Circular imports are detected and prevented
- Later imports override earlier ones
- All scenarios are merged

## Expression System

### Variable References
```yaml
# Reference variables (no quotes)
value: "user_name"
condition: "user_age > 18"
```

### String Literals
```yaml
# String literals (with quotes)
value: '"hello world"'
method: '"POST"'
```

### Complex Expressions
```yaml
# Arithmetic
value: "user_age + 1"
value: "price * 1.1"

# String concatenation
message: '"User: " + user_name + " is " + string(user_age) + " years old"'

# Boolean logic
condition: "user_age > 18 && user_status == 'active'"

# Array operations
condition: "len(user_list) > 0"
value: "user_list[0]"

# Object access
value: "response.data.user_id"
```

## Error Handling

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

## Command Line Interface

### Basic Usage
```bash
./bddrunner -config <config.yaml> [-debug] [-scenarios <scenario1,scenario2>]
```

### Options
- `-config`: BDD test configuration file (YAML)
- `-debug`: Enable debug mode
- `-scenarios`: Comma-separated list of scenario names to run

### Examples
```bash
# Run all scenarios
./bddrunner -config example/basic_example.yaml

# Run with debug mode
./bddrunner -config example/basic_example.yaml -debug

# Run specific scenarios
./bddrunner -config example/macro_example.yaml -scenarios "user_management_test"
```

This API reference provides comprehensive documentation for all BDD Runner features and capabilities.
