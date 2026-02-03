package lti

import (
    "crypto/rsa"
    "crypto/x509"
    "encoding/base64"
    "encoding/json"
    "encoding/pem"
    "fmt"
    "math/big"
    "net/http"
    "os"
)

type JWKSHandler struct {
    publicKeyPath string
    keyID         string
}

func NewJWKSHandler(publicKeyPath, keyID string) *JWKSHandler {
    return &JWKSHandler{
        publicKeyPath: publicKeyPath,
        keyID:         keyID,
    }
}

func (h *JWKSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    jwks, err := h.generateJWKS()
    if err != nil {
        http.Error(w, fmt.Sprintf("failed to generate JWKS: %v", err), http.StatusInternalServerError)
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(jwks)
}

func (h *JWKSHandler) generateJWKS() (*JWKS, error) {
    // Read public key file
    pubKeyData, err := os.ReadFile(h.publicKeyPath)
    if err != nil {
        return nil, fmt.Errorf("reading public key: %w", err)
    }
    
    // Parse PEM block
    block, _ := pem.Decode(pubKeyData)
    if block == nil {
        return nil, fmt.Errorf("failed to parse PEM block")
    }
    
    // Parse public key
    pub, err := x509.ParsePKIXPublicKey(block.Bytes)
    if err != nil {
        return nil, fmt.Errorf("parsing public key: %w", err)
    }
    
    rsaPub, ok := pub.(*rsa.PublicKey)
    if !ok {
        return nil, fmt.Errorf("not an RSA public key")
    }
    
    // Convert to JWK format
    jwk := JWK{
        Kty: "RSA",
        Use: "sig",
        Kid: h.keyID,
        Alg: "RS256",
        N:   base64.RawURLEncoding.EncodeToString(rsaPub.N.Bytes()),
        E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaPub.E)).Bytes()),
    }
    
    return &JWKS{
        Keys: []JWK{jwk},
    }, nil
}
