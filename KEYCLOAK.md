# Qadam session setup

Serve the UI and /api on one HTTPS origin. Keep Go bound to loopback. Set DEMO_MODE=false, KEYCLOAK_ISSUER to the HTTPS realm URL, KEYCLOAK_CLIENT_ID, KEYCLOAK_CLIENT_SECRET from private runtime configuration and KEYCLOAK_REDIRECT_URI to the exact HTTPS origin plus /api/auth/callback. Use VITE_AUTH_MODE=keycloak and leave VITE_DATA_MODE unset. Keep secrets out of Vite.

Configure a confidential Keycloak client with standard flow, S256 PKCE and the exact callback only. Enable verified email, SMTP, registration and forgot-password flow. Enforce OTP for administrators in the realm. Keep provider logins disabled until their credentials are registered. The API uses the realm's token and UserInfo endpoints. No browser ID token is accepted.

Create actor bindings only from verified onboarding records. The actor UUID must match an existing owner or team. Project access also requires an active delivery_members row. Company verification is independent. Revoke bindings and membership explicitly when removing access. Local logout revokes Qadam sessions only. The realm SSO session has a separate lifetime.

GET /api/auth/session returns data with accountId, actorId, role, name, devices, csrf. Writes need X-CSRF-Token. POST /api/auth/logout-all revokes all local devices. Do not cache session data. The login limiter uses the immediate peer address, so set client-aware limits at the trusted ingress too.

Before deployment check revoked membership, foreign draft IDs, CSRF, callback replay, unverified accounts, OTP, session expiry, duplicate tabs and pre-existing task handlers. Project invitation management and automated provisioning are pending.
