package lti

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
	"time"
	"log"
)

type RegistrationHandler struct {
    baseURL       string
    publicJWKSURL string
    storage       RegistrationStorage
}

// RegistrationStorage interface for persisting registrations
type RegistrationStorage interface {
    SaveRegistration(ctx context.Context, reg *PlatformRegistration) error
    GetRegistration(ctx context.Context, issuer, clientID string) (*PlatformRegistration, error)
}

func NewRegistrationHandler(baseURL, publicJWKSURL string, storage RegistrationStorage) *RegistrationHandler {
    return &RegistrationHandler{
        baseURL:       baseURL,
        publicJWKSURL: publicJWKSURL,
        storage:       storage,
    }
}

// HandleDynamicRegistration handles the dynamic registration flow
func (h *RegistrationHandler) HandleDynamicRegistration(w http.ResponseWriter, r *http.Request) {
	log.Println("HandleDynamicRegistration")
    ctx := r.Context()
    
    // Step 1: Extract registration token and OpenID configuration URL
    openidConfigURL := r.URL.Query().Get("openid_configuration")
    registrationToken := r.URL.Query().Get("registration_token")
    
    if openidConfigURL == "" {
        http.Error(w, "missing openid_configuration parameter", http.StatusBadRequest)
        return
    }
    
    // Step 2: Fetch platform's OpenID configuration
    platformConfig, err := h.fetchPlatformConfiguration(ctx, openidConfigURL, registrationToken)
    if err != nil {
        http.Error(w, fmt.Sprintf("failed to fetch platform configuration: %v", err), http.StatusInternalServerError)
        return
    }
    
    // Step 3: Build registration request
    registrationRequest := h.buildRegistrationRequest()
    
    // Step 4: Send registration request to platform
    registrationResponse, err := h.sendRegistrationRequest(ctx, platformConfig.RegistrationEndpoint, registrationRequest, registrationToken)
    if err != nil {
        http.Error(w, fmt.Sprintf("failed to register with platform: %v", err), http.StatusInternalServerError)
        return
    }
    
    // Step 5: Store the registration
    platformReg := &PlatformRegistration{
        ID:                    fmt.Sprintf("%s-%s", platformConfig.Issuer, registrationResponse.ClientID),
        Issuer:                platformConfig.Issuer,
        ClientID:              registrationResponse.ClientID,
        AuthorizationEndpoint: platformConfig.AuthorizationEndpoint,
        TokenEndpoint:         platformConfig.TokenEndpoint,
        JWKSURI:               platformConfig.JWKSURI,
        DeploymentIDs:         []string{}, // Will be populated on first launch
        CreatedAt:             time.Now(),
        UpdatedAt:             time.Now(),
    }
    
    if err := h.storage.SaveRegistration(ctx, platformReg); err != nil {
        http.Error(w, fmt.Sprintf("failed to save registration: %v", err), http.StatusInternalServerError)
        return
    }
    
    // Step 6: Respond with success page
    w.Header().Set("Content-Type", "text/html")
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, `
        <!DOCTYPE html>
        <html>
        <head>
            <title>Registration Successful</title>
        </head>
        <body>
            <h1>LTI Tool Registration Successful</h1>
            <p>Client ID: %s</p>
            <p>Issuer: %s</p>
            <p>You can now close this window and return to your LMS.</p>
        </body>
        </html>
    `, registrationResponse.ClientID, platformConfig.Issuer)
}

// fetchPlatformConfiguration retrieves the OpenID configuration from the platform
func (h *RegistrationHandler) fetchPlatformConfiguration(ctx context.Context, configURL, token string) (*PlatformConfiguration, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", configURL, nil)
    if err != nil {
        return nil, fmt.Errorf("creating request: %w", err)
    }
    
    // Add registration token if provided
    if token != "" {
        req.Header.Set("Authorization", "Bearer "+token)
    }
    
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("fetching configuration: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(body))
    }
    
    var config PlatformConfiguration
    if err := json.NewDecoder(resp.Body).Decode(&config); err != nil {
        return nil, fmt.Errorf("decoding configuration: %w", err)
    }
    
    return &config, nil
}

// buildRegistrationRequest creates the tool registration payload
func (h *RegistrationHandler) buildRegistrationRequest() *ToolRegistrationRequest {
    return &ToolRegistrationRequest{
        ApplicationType: "web",
        ResponseTypes:   []string{"id_token"},
        GrantTypes:      []string{"implicit", "client_credentials"},
        InitiateLoginURI: h.baseURL + "/lti/login",
        RedirectURIs: []string{
            h.baseURL + "/lti/launch",
        },
        ClientName:              "My LTI Tool",
        JWKSURI:                 h.publicJWKSURL,
        TokenEndpointAuthMethod: "private_key_jwt",
        Scope: "https://purl.imsglobal.org/spec/lti-ags/scope/lineitem " +
               "https://purl.imsglobal.org/spec/lti-ags/scope/result.readonly " +
               "https://purl.imsglobal.org/spec/lti-ags/scope/score " +
               "https://purl.imsglobal.org/spec/lti-nrps/scope/contextmembership.readonly",
        LtiToolConfiguration: &LtiToolConfiguration{
            Domain:        strings.TrimPrefix(h.baseURL, "https://"),
            Description:   "An LTI 1.3 Tool",
            TargetLinkURI: h.baseURL + "/lti/launch",
            Claims: []string{
                "iss",
                "sub",
                "name",
                "given_name",
                "family_name",
                "email",
                "https://purl.imsglobal.org/spec/lti/claim/deployment_id",
                "https://purl.imsglobal.org/spec/lti/claim/target_link_uri",
                "https://purl.imsglobal.org/spec/lti/claim/context",
                "https://purl.imsglobal.org/spec/lti/claim/resource_link",
                "https://purl.imsglobal.org/spec/lti/claim/roles",
                "https://purl.imsglobal.org/spec/lti-ags/claim/endpoint",
                "https://purl.imsglobal.org/spec/lti-nrps/claim/namesroleservice",
            },
            Messages: []MessageConfig{
                {
                    Type:          "LtiResourceLinkRequest",
                    TargetLinkURI: h.baseURL + "/lti/launch",
                    Label:         "My Tool",
                },
                {
                    Type:          "LtiDeepLinkingRequest",
                    TargetLinkURI: h.baseURL + "/lti/deep-link",
                    Label:         "Select Content",
                },
            },
        },
    }
}

// sendRegistrationRequest sends the registration to the platform
func (h *RegistrationHandler) sendRegistrationRequest(ctx context.Context, registrationEndpoint string, regReq *ToolRegistrationRequest, token string) (*RegistrationResponse, error) {
    payload, err := json.Marshal(regReq)
    if err != nil {
        return nil, fmt.Errorf("marshaling request: %w", err)
    }
    
    req, err := http.NewRequestWithContext(ctx, "POST", registrationEndpoint, strings.NewReader(string(payload)))
    if err != nil {
        return nil, fmt.Errorf("creating request: %w", err)
    }
    
    req.Header.Set("Content-Type", "application/json")
    if token != "" {
        req.Header.Set("Authorization", "Bearer "+token)
    }
    
    resp, err := http.DefaultClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("sending registration: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("registration failed with status %d: %s", resp.StatusCode, string(body))
    }
    
    var regResp RegistrationResponse
    if err := json.NewDecoder(resp.Body).Decode(&regResp); err != nil {
        return nil, fmt.Errorf("decoding response: %w", err)
    }
    
    return &regResp, nil
}
