## Usage Flow

1. **Initiate registration from your LMS** (e.g., Canvas):
   - Go to Developer Keys → Add LTI Key → Method: Manual Entry or URL
   - Provide your registration initiation URL: `https://yourtool.com/lti/register`

2. **LMS redirects to your endpoint** with parameters:
```
   https://yourtool.com/lti/register?
     openid_configuration=https://canvas.instructure.com/api/lti/security/openid-configuration
     &registration_token=eyJ...
