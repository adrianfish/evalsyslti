package main

import (
    "context"
    "encoding/json"
    "fmt"
    "sync"
    
    "github.com/adrianfish/evalsys/lti"
)

// Simple in-memory storage (use a real database in production)
type InMemoryStorage struct {
    mu            sync.RWMutex
    registrations map[string]*lti.PlatformRegistration
}

func NewYourRegistrationStorage() *InMemoryStorage {
    return &InMemoryStorage{
        registrations: make(map[string]*lti.PlatformRegistration),
    }
}

func (s *InMemoryStorage) SaveRegistration(ctx context.Context, reg *lti.PlatformRegistration) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    key := fmt.Sprintf("%s:%s", reg.Issuer, reg.ClientID)
    s.registrations[key] = reg
    
    // Log for debugging
    data, _ := json.MarshalIndent(reg, "", "  ")
    fmt.Printf("Saved registration:\n%s\n", string(data))
    
    return nil
}

func (s *InMemoryStorage) GetRegistration(ctx context.Context, issuer, clientID string) (*lti.PlatformRegistration, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    key := fmt.Sprintf("%s:%s", issuer, clientID)
    reg, ok := s.registrations[key]
    if !ok {
        return nil, fmt.Errorf("registration not found")
    }
    
    return reg, nil
}
```

## Usage Flow

1. **Initiate registration from your LMS** (e.g., Canvas):
   - Go to Developer Keys → Add LTI Key → Method: Manual Entry or URL
   - Provide your registration initiation URL: `https://yourtool.com/lti/register`

2. **LMS redirects to your endpoint** with parameters:
```
   https://yourtool.com/lti/register?
     openid_configuration=https://canvas.instructure.com/api/lti/security/openid-configuration
     &registration_token=eyJ...
