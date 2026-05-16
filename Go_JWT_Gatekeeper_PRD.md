# Product Requirements Document (PRD)

**Project Title:** Go Custom Auth Middleware (Go JWT Gatekeeper)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** Backend Engineers, Security Engineers.

## 1. Executive Summary & Objective
API security is paramount. This project implements a lightweight Go HTTP middleware that intercepts requests, checks for a Bearer token in the `Authorization` header, and validates a custom JWT (JSON Web Token). Only requests with valid tokens are allowed to proceed to the main handler.

## 2. Core Features & Capabilities
- **Token Extraction:** Extracts the JWT from the `Authorization: Bearer <token>` header.
- **Signature Validation:** Uses HMAC-SHA256 (via a simplified custom implementation or standard crypto) to verify the token signature against a known secret.
- **Expiration Check:** Validates the `exp` claim to reject expired tokens.
- **Middleware Pattern:** Wraps standard `http.Handler` interfaces natively.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `net/http`, `crypto/hmac`, `crypto/sha256`, `encoding/base64`, `encoding/json`

### 3.1 Required Directory Structure
```text
Go_JWT_Gatekeeper/
├── Go_JWT_Gatekeeper_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── auth/
│   └── middleware.go
└── auth/
    └── middleware_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Security Tooling.
- **Commit Strategy:** 
  - `init Go custom JWT auth middleware project`
  - `implement token parsing and signature validation`
  - `add HTTP middleware wrapper and unit tests`

## 5. Security & Edge Cases
- **Missing Header:** Returns 401 Unauthorized if the header is absent.
- **Malformed Tokens:** Returns 401 Unauthorized if the token isn't in 3 parts (header.payload.signature).
- **Timing Attacks:** Uses `hmac.Equal` to prevent timing side-channel attacks during signature verification.
