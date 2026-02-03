package lti

import (
    "time"
)

// OpenID Configuration from the platform
type PlatformConfiguration struct {
    Issuer                            string   `json:"issuer"`
    AuthorizationEndpoint             string   `json:"authorization_endpoint"`
    TokenEndpoint                     string   `json:"token_endpoint"`
    JWKSURI                           string   `json:"jwks_uri"`
    RegistrationEndpoint              string   `json:"registration_endpoint"`
    ScopesSupported                   []string `json:"scopes_supported,omitempty"`
    ResponseTypesSupported            []string `json:"response_types_supported"`
    SubjectTypesSupported             []string `json:"subject_types_supported"`
    IDTokenSigningAlgValuesSupported  []string `json:"id_token_signing_alg_values_supported"`
    ClaimsSupported                   []string `json:"claims_supported,omitempty"`
    LtiPlatformConfiguration          string   `json:"https://purl.imsglobal.org/spec/lti-platform-configuration,omitempty"`
}

// Tool Registration Request
type ToolRegistrationRequest struct {
    ApplicationType            string   `json:"application_type"`
    ResponseTypes              []string `json:"response_types"`
    GrantTypes                 []string `json:"grant_types"`
    InitiateLoginURI           string   `json:"initiate_login_uri"`
    RedirectURIs               []string `json:"redirect_uris"`
    ClientName                 string   `json:"client_name"`
    JWKSURI                    string   `json:"jwks_uri,omitempty"`
    JWKS                       *JWKS    `json:"jwks,omitempty"`
    TokenEndpointAuthMethod    string   `json:"token_endpoint_auth_method"`
    Scope                      string   `json:"scope,omitempty"`
    LtiToolConfiguration       *LtiToolConfiguration `json:"https://purl.imsglobal.org/spec/lti-tool-configuration,omitempty"`
}

// LTI-specific tool configuration
type LtiToolConfiguration struct {
    Domain             string              `json:"domain"`
    Description        string              `json:"description,omitempty"`
    TargetLinkURI      string              `json:"target_link_uri"`
    CustomParameters   map[string]string   `json:"custom_parameters,omitempty"`
    Claims             []string            `json:"claims,omitempty"`
    Messages           []MessageConfig     `json:"messages,omitempty"`
}

// Message type configurations
type MessageConfig struct {
    Type          string            `json:"type"`
    TargetLinkURI string            `json:"target_link_uri,omitempty"`
    Label         string            `json:"label,omitempty"`
    IconURI       string            `json:"icon_uri,omitempty"`
    CustomParameters map[string]string `json:"custom_parameters,omitempty"`
}

// JWKS (JSON Web Key Set)
type JWKS struct {
    Keys []JWK `json:"keys"`
}

type JWK struct {
    Kty string `json:"kty"`
    Use string `json:"use,omitempty"`
    Kid string `json:"kid"`
    Alg string `json:"alg,omitempty"`
    N   string `json:"n"`
    E   string `json:"e"`
}

// Registration Response from platform
type RegistrationResponse struct {
    ClientID                string   `json:"client_id"`
    ClientSecret            string   `json:"client_secret,omitempty"`
    RegistrationAccessToken string   `json:"registration_access_token,omitempty"`
    RegistrationClientURI   string   `json:"registration_client_uri,omitempty"`
    ClientIDIssuedAt        int64    `json:"client_id_issued_at,omitempty"`
    ClientSecretExpiresAt   int64    `json:"client_secret_expires_at,omitempty"`
    // Echoed fields
    ApplicationType         string   `json:"application_type,omitempty"`
    ResponseTypes           []string `json:"response_types,omitempty"`
    GrantTypes              []string `json:"grant_types,omitempty"`
    InitiateLoginURI        string   `json:"initiate_login_uri,omitempty"`
    RedirectURIs            []string `json:"redirect_uris,omitempty"`
}

// Stored Registration (what you save to your database)
type PlatformRegistration struct {
    ID                    string    `json:"id"`
    Issuer                string    `json:"issuer"`
    ClientID              string    `json:"client_id"`
    AuthorizationEndpoint string    `json:"authorization_endpoint"`
    TokenEndpoint         string    `json:"token_endpoint"`
    JWKSURI               string    `json:"jwks_uri"`
    DeploymentIDs         []string  `json:"deployment_ids"`
    CreatedAt             time.Time `json:"created_at"`
    UpdatedAt             time.Time `json:"updated_at"`
}
