package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"time"
)

// applyAPISignature generate and set signature header based on sign configuration (maintain compatibility with previous behavior)
func api_sign(req *http.Request, signCfg map[string]interface{}, body []byte) error {

	merchantID, _ := signCfg["merchant_id"].(string)
	privB64, _ := signCfg["private_key"].(string)
	if merchantID == "" || privB64 == "" {
		return fmt.Errorf("api_sign requires merchant_id and private_key")
	}

	// body sha256 -> base64
	sum := sha256.Sum256(body)
	bodySha256B64 := base64.StdEncoding.EncodeToString(sum[:])

	// ts & string to sign
	ts := fmt.Sprintf("%d", time.Now().Unix())
	stringToSign := fmt.Sprintf("ts=%s&merchant_id=%s&body_sha256_base64=%s", ts, merchantID, bodySha256B64)

	// decode private key (32-byte seed or 64-byte private key)
	privBytes, err := base64.StdEncoding.DecodeString(privB64)
	if err != nil {
		return fmt.Errorf("failed to decode private key: %w", err)
	}
	var priv ed25519.PrivateKey
	switch len(privBytes) {
	case ed25519.SeedSize:
		priv = ed25519.NewKeyFromSeed(privBytes)
	case ed25519.PrivateKeySize:
		priv = ed25519.PrivateKey(privBytes)
	default:
		return fmt.Errorf("invalid ed25519 key length: %d", len(privBytes))
	}

	sig := ed25519.Sign(priv, []byte(stringToSign))
	sigB64 := base64.StdEncoding.EncodeToString(sig)
	signatureHeader := fmt.Sprintf("ts=%s,sig=%s", ts, sigB64)
	req.Header.Set("X-Signature", signatureHeader)

	// Detailed debug log
	fmt.Printf("[DEBUG] API Signature Generation:\n")
	fmt.Printf("  Merchant ID: %s\n", merchantID)
	fmt.Printf("  Private Key (first 20 chars): %s...\n", privB64[:20])
	fmt.Printf("  Timestamp: %s\n", ts)
	fmt.Printf("  Body SHA256 Base64: %s\n", bodySha256B64)
	fmt.Printf("  String to Sign: %s\n", stringToSign)
	fmt.Printf("  Signature Base64: %s\n", sigB64)
	fmt.Printf("  X-Signature Header: %s\n", signatureHeader)
	fmt.Printf("  Request URL: %s\n", req.URL.String())
	fmt.Printf("  Request Method: %s\n", req.Method)
	fmt.Printf("  Request Headers: %v\n", req.Header)

	return nil
}
