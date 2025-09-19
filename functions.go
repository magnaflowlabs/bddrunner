package main

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// Inline function type definition - directly use expr library compatible signature
type InlineFunc func(args ...interface{}) (interface{}, error)

// Get all inline functions
func getAllInlineFunctions() map[string]InlineFunc {
	return map[string]InlineFunc{
		// Time related
		"now_ms": nowMs,
		"now_ts": nowTs,

		// UUID related
		"uuid_v4": uuidV4,

		// Random string
		"random_string": randomString,

		// Base64 encoding/decoding
		"base64_encode": base64Encode,
		"base64_decode": base64Decode,

		// JSON encoding/decoding
		"json_encode": jsonEncode,
		"json_decode": jsonDecode,

		// Hash functions
		"md5_hash":    md5Hash,
		"sha256_hash": sha256Hash,
		"hmac_sha256": hmacSha256,

		// Passkey related
		"passkey_generate_keypair":   passkeyGenerateKeypair,
		"passkey_client_data":        passkeyClientData,
		"passkey_authenticator_data": passkeyAuthenticatorData,
		"passkey_signature":          passkeySignature,
		"passkey_attestation_object": passkeyAttestationObject,
	}
}

// Time related functions
func nowMs(args ...interface{}) (interface{}, error) {
	return time.Now().UnixMilli(), nil
}

func nowTs(args ...interface{}) (interface{}, error) {
	return time.Now().Unix(), nil
}

// UUID related functions
func uuidV4(args ...interface{}) (interface{}, error) {
	uuid := make([]byte, 16)
	if _, err := rand.Read(uuid); err != nil {
		return nil, err
	}
	// Set version and variant bits
	uuid[6] = (uuid[6] & 0x0f) | 0x40 // Version 4
	uuid[8] = (uuid[8] & 0x3f) | 0x80 // Variant bit
	return fmt.Sprintf("%x-%x-%x-%x-%x", uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:]), nil
}

// Random string functions
func randomString(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("length parameter is required")
	}

	length := 0
	switch v := args[0].(type) {
	case int:
		length = v
	case float64:
		length = int(v)
	case string:
		if parsed, err := strconv.Atoi(v); err == nil {
			length = parsed
		} else {
			return nil, fmt.Errorf("length parameter must be a number")
		}
	default:
		return nil, fmt.Errorf("length parameter must be a number")
	}

	if length <= 0 {
		return nil, fmt.Errorf("length must be greater than 0")
	}

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := range result {
		b := make([]byte, 1)
		rand.Read(b)
		result[i] = charset[int(b[0])%len(charset)]
	}
	return string(result), nil
}

// Base64 encoding/decoding functions
func base64Encode(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("data parameter is required")
	}
	data, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("data parameter must be string")
	}
	return base64.StdEncoding.EncodeToString([]byte(data)), nil
}

func base64Decode(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("data parameter is required")
	}
	data, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("data parameter must be string")
	}
	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, err
	}
	return string(decoded), nil
}

// JSON encoding/decoding functions
func jsonEncode(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("obj parameter is required")
	}
	obj := args[0]
	if obj == nil {
		return nil, fmt.Errorf("obj parameter is required")
	}

	// Support map[string]interface{} and map[interface{}]interface{} types
	var jsonObj interface{}
	if mapStr, ok := obj.(map[string]interface{}); ok {
		jsonObj = mapStr
	} else if mapInterface, ok := obj.(map[interface{}]interface{}); ok {
		// Convert map[interface{}]interface{} to map[string]interface{}
		convertedMap, err := ConvertToMapStringInterface(mapInterface)
		if err != nil {
			return nil, fmt.Errorf("failed to convert map: %w", err)
		}
		jsonObj = convertedMap
	} else {
		return nil, fmt.Errorf("obj parameter must be a map, got %T", obj)
	}

	b, err := json.Marshal(jsonObj)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

func jsonDecode(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("data parameter is required")
	}
	data, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("data parameter must be string")
	}
	var obj map[string]interface{}
	if err := json.Unmarshal([]byte(data), &obj); err != nil {
		return nil, err
	}
	return obj, nil
}

// Hash functions
func md5Hash(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("data parameter is required")
	}
	data, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("data parameter must be string")
	}
	hash := md5.Sum([]byte(data))
	return fmt.Sprintf("%x", hash), nil
}

func sha256Hash(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("data parameter is required")
	}
	data, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("data parameter must be string")
	}
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash), nil
}

func hmacSha256(args ...interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("message and key parameters are required")
	}
	message, ok1 := args[0].(string)
	key, ok2 := args[1].(string)
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("message and key parameters must be strings")
	}
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(message))
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// Passkey related functions
func passkeyGenerateKeypair(args ...interface{}) (interface{}, error) {
	pubKey, privKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, err
	}

	derPubKey, err := x509.MarshalPKIXPublicKey(pubKey)
	if err != nil {
		return nil, err
	}

	derPrivKey, err := x509.MarshalPKCS8PrivateKey(privKey)
	if err != nil {
		return nil, err
	}

	credentialID := make([]byte, 16)
	rand.Read(credentialID)

	return map[string]interface{}{
		"public_key":    base64.StdEncoding.EncodeToString(derPubKey),
		"private_key":   base64.StdEncoding.EncodeToString(derPrivKey),
		"credential_id": base64.StdEncoding.EncodeToString(credentialID),
	}, nil
}

func passkeyClientData(args ...interface{}) (interface{}, error) {
	if len(args) < 3 {
		return nil, fmt.Errorf("challenge, origin and crossOrigin parameters required")
	}
	challenge, ok1 := args[0].(string)
	origin, ok2 := args[1].(string)
	crossOrigin, ok3 := args[2].(bool)
	if !ok1 || !ok2 || !ok3 {
		return nil, fmt.Errorf("challenge and origin must be strings, crossOrigin must be bool")
	}

	// Challenge needs base64 URL encoding (WebAuthn standard)
	challengeB64 := base64.RawURLEncoding.EncodeToString([]byte(challenge))

	clientData := map[string]interface{}{
		"type":        "webauthn.get",
		"challenge":   challengeB64,
		"origin":      origin,
		"crossOrigin": crossOrigin,
	}

	jsonData, err := json.Marshal(clientData)
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.EncodeToString(jsonData), nil
}

func passkeyAuthenticatorData(args ...interface{}) (interface{}, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("rp_id parameter is required")
	}
	rpID, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("rp_id parameter must be string")
	}

	// WebAuthn authenticator data format:
	// - RP ID Hash (32 bytes)
	// - Flags (1 byte): 0x01 = user present, 0x04 = user verified, 0x40 = attested credential data present
	// - Signature Counter (4 bytes)
	// - Attested Credential Data (optional)
	// - Extensions (optional)

	// Generate RP ID Hash (32 bytes) - use SHA256(rp_id)
	hasher := sha256.New()
	hasher.Write([]byte(rpID))
	rpIDHash := hasher.Sum(nil)

	// Flags: 0x05 = user present (0x01) + user verified (0x04)
	// Note: For verification (verify_finish), do not set 0x40 bit (attested credential data present)
	flags := byte(0x05)

	// Signature Counter (4 bytes) - use fixed value 0, conforming to WebAuthn standard
	signatureCounter := []byte{0x00, 0x00, 0x00, 0x00}

	// Combine authenticator data
	authData := make([]byte, 0, 37)
	authData = append(authData, rpIDHash...)         // 32 bytes
	authData = append(authData, flags)               // 1 byte
	authData = append(authData, signatureCounter...) // 4 bytes

	return base64.StdEncoding.EncodeToString(authData), nil
}

func passkeySignature(args ...interface{}) (interface{}, error) {
	if len(args) < 4 {
		return nil, fmt.Errorf("challenge, private_key, origin and crossOrigin parameters required")
	}
	challenge, ok1 := args[0].(string)
	privateKey, ok2 := args[1].(string)
	origin, ok3 := args[2].(string)
	crossOrigin, ok4 := args[3].(bool)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, fmt.Errorf("challenge, private_key, origin must be strings, crossOrigin must be bool")
	}

	// Parse private key
	privKeyBytes, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		return nil, err
	}

	privKey, err := x509.ParsePKCS8PrivateKey(privKeyBytes)
	if err != nil {
		return nil, err
	}

	ed25519PrivKey, ok := privKey.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not Ed25519 private key")
	}

	// Generate client data (challenge needs base64 URL encoding)
	challengeB64 := base64.RawURLEncoding.EncodeToString([]byte(challenge))
	// Use consistent field order with server
	clientDataJSON := fmt.Sprintf(`{"challenge":"%s","crossOrigin":%t,"origin":"%s","type":"webauthn.get"}`,
		challengeB64, crossOrigin, origin)
	clientDataBytes := []byte(clientDataJSON)
	clientDataHash := sha256.Sum256(clientDataBytes)

	// Generate correct authenticator data (consistent with passkey_authenticator_data function)
	if len(args) < 5 {
		return nil, fmt.Errorf("rp_id parameter is required")
	}
	rpID, ok := args[4].(string)
	if !ok {
		return nil, fmt.Errorf("rp_id parameter must be string")
	}
	hasher := sha256.New()
	hasher.Write([]byte(rpID))
	rpIDHash := hasher.Sum(nil)

	// Flags: 0x05 = user present (0x01) + user verified (0x04)
	flags := byte(0x05)

	// Signature Counter (4 bytes) - use fixed value 0, conforming to WebAuthn standard
	signatureCounter := []byte{0x00, 0x00, 0x00, 0x00}

	// Combine authenticator data
	authData := make([]byte, 0, 37)
	authData = append(authData, rpIDHash...)         // 32 bytes
	authData = append(authData, flags)               // 1 byte
	authData = append(authData, signatureCounter...) // 4 bytes

	// Create signature message: authData + clientDataHash
	message := append(authData, clientDataHash[:]...)

	// Sign with Ed25519 private key
	signature := ed25519.Sign(ed25519PrivKey, message)

	return base64.StdEncoding.EncodeToString(signature), nil
}

func passkeyAttestationObject(args ...interface{}) (interface{}, error) {
	if len(args) != 2 {
		return nil, fmt.Errorf("passkey_attestation_object requires 2 parameters, got %d", len(args))
	}

	// Parameter 1: public_key (string)
	_, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("passkey_attestation_object: first parameter must be string, got %T", args[0])
	}

	// Parameter 2: authenticator_data (string)
	_, ok = args[1].(string)
	if !ok {
		return nil, fmt.Errorf("passkey_attestation_object: second parameter must be string, got %T", args[1])
	}

	// Generate random attestation object
	attestationObject := make([]byte, 64)
	rand.Read(attestationObject)
	return base64.StdEncoding.EncodeToString(attestationObject), nil
}
