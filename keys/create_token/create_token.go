package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func b64urlJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		log.Fatalf("json marshal: %v", err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func b64url(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

func loadRSAPrivateKeyPEM(path string) *rsa.PrivateKey {
	pemBytes, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("read private key: %v", err)
	}
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		log.Fatalf("failed to decode PEM: %s", path)
	}

	switch block.Type {
	case "RSA PRIVATE KEY":
		key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			log.Fatalf("parse PKCS1 private key: %v", err)
		}
		return key
	case "PRIVATE KEY":
		anyKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			log.Fatalf("parse PKCS8 private key: %v", err)
		}
		key, ok := anyKey.(*rsa.PrivateKey)
		if !ok {
			log.Fatalf("PKCS8 key is not RSA: %T", anyKey)
		}
		return key
	default:
		log.Fatalf("unsupported private key PEM type: %s", block.Type)
		return nil
	}
}

func main() {
	var (
		keyPath = flag.String("key", "jwt_private.pem", "path to RSA private key PEM")
		kid     = flag.String("kid", "poc-001", "JWT header kid (must match jwks.json)")
		iss     = flag.String("iss", "et-poc", "issuer (iss)")
		aud     = flag.String("aud", "et-poc-users", "audience (aud). Comma-separated for multiple.")
		sub     = flag.String("sub", "user-123", "subject (sub)")
		email   = flag.String("email", "user@example.com", "email claim")
		tenant  = flag.String("tenant", "tenant-abc", "tenant_id claim")
		ttl     = flag.Duration("ttl", 30*time.Minute, "token TTL, like 15m, 1h")
	)
	flag.Parse()

	priv := loadRSAPrivateKeyPEM(*keyPath)

	now := time.Now().Unix()
	exp := time.Now().Add(*ttl).Unix()

	header := map[string]any{
		"typ": "JWT",
		"alg": "RS256",
		"kid": *kid,
	}

	var audClaim any
	if strings.Contains(*aud, ",") {
		parts := strings.Split(*aud, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		audClaim = parts
	} else {
		audClaim = *aud
	}

	payload := map[string]any{
		"iss":       *iss,
		"aud":       audClaim,
		"sub":       *sub,
		"iat":       now,
		"exp":       exp,
		"email":     *email,
		"tenant_id": *tenant,
	}

	unsigned := b64urlJSON(header) + "." + b64urlJSON(payload)

	h := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, h[:])
	if err != nil {
		log.Fatalf("sign: %v", err)
	}

	token := unsigned + "." + b64url(sig)
	fmt.Println(token)
}
