#!/bin/bash
# private key (keep secret)
openssl genrsa -out jwt_private.pem 2048

# public key
openssl rsa -in jwt_private.pem -pubout -out jwt_public.pem
