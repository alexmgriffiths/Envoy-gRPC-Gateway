package main

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
)

type jwks struct {
	Keys []jwk `json:"keys"`
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use,omitempty"`
	Alg string `json:"alg,omitempty"`
	N   string `json:"n"`
	E   string `json:"e"`
}

func b64url(data []byte) string {
	// Raw, URL-safe base64 (no padding) as required by JWK/JWT
	return base64.RawURLEncoding.EncodeToString(data)
}

func intToB64Url(i int) string {
	// Exponent is typically 65537; represent as big-endian bytes without leading zero trimming issues.
	b := big.NewInt(int64(i)).Bytes()
	return b64url(b)
}

func main() {
	pubPath := flag.String("pub", "jwt_public.pem", "path to RSA public key PEM")
	kid := flag.String("kid", "poc-001", "key id (kid) to embed in JWKS")
	alg := flag.String("alg", "RS256", "alg to embed in JWKS")
	flag.Parse()

	pemBytes, err := os.ReadFile(*pubPath)
	if err != nil {
		log.Fatalf("read pub key: %v", err)
	}

	block, _ := pem.Decode(pemBytes)
	if block == nil {
		log.Fatalf("failed to decode PEM in %s", *pubPath)
	}

	var pubAny any
	switch block.Type {
	case "PUBLIC KEY":
		pubAny, err = x509.ParsePKIXPublicKey(block.Bytes)
	case "RSA PUBLIC KEY":
		pubAny, err = x509.ParsePKCS1PublicKey(block.Bytes)
	default:
		log.Fatalf("unsupported PEM type: %s", block.Type)
	}
	if err != nil {
		log.Fatalf("parse public key: %v", err)
	}

	pub, ok := pubAny.(*rsa.PublicKey)
	if !ok {
		log.Fatalf("not an RSA public key (got %T)", pubAny)
	}

	out := jwks{
		Keys: []jwk{
			{
				Kty: "RSA",
				Kid: *kid,
				Use: "sig",
				Alg: *alg,
				N:   b64url(pub.N.Bytes()),
				E:   intToB64Url(pub.E),
			},
		},
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		log.Fatalf("encode jwks: %v", err)
	}

	fmt.Fprintln(os.Stderr, "JWKS generated")
}
