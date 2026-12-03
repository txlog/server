# How to Configure OIDC Authentication

This guide explains how to configure OpenID Connect (OIDC) authentication for the Txlog Server. This allows users to log
in using your existing identity provider (e.g., Google, Keycloak, Okta).

## Prerequisites

- An OIDC Identity Provider (IdP).
- A Client ID and Client Secret from your IdP.
- The Redirect URL registered in your IdP: `https://<your-server-domain>/auth/callback` (or
  `http://localhost:8080/auth/callback` for local dev).

## Configuration Steps

1. **Open your `.env` file** (or configure environment variables in your deployment).

2. **Set the OIDC variables**:

   ```bash
   # The base URL of your Identity Provider
   OIDC_ISSUER_URL=https://accounts.google.com

   # Your Client ID
   OIDC_CLIENT_ID=your-client-id

   # Your Client Secret
   OIDC_CLIENT_SECRET=your-client-secret

   # The callback URL (must match what is registered in the IdP)
   OIDC_REDIRECT_URL=http://localhost:8080/auth/callback
   ```

   > [!IMPORTANT] Txlog Server always verifies the TLS certificate of the `OIDC_ISSUER_URL`. Ensure your provider's
   > certificate is valid and trusted by the Txlog Server host. Insecure/skip-verify modes are not supported for
   > security reasons.

3. **Restart the Server**.

4. **Verify**:
   - Go to the login page (`/login`).
   - You should see a "Login with OIDC" (or similar) button.
   - Click it to start the authentication flow.

## Accounts that also sign in through LDAP

A user is recognized by the provider's subject (`sub`). On a first OIDC sign-in, an existing account with the same
email (for example one created by LDAP) is taken over only when the provider marks the email as verified
(`email_verified`). Otherwise the sign-in fails with "email not verified", so that nobody can claim another user's
account by typing their address at a provider that does not check it.

## Troubleshooting

- **"Issuer URL mismatch"**: Ensure `OIDC_ISSUER_URL` exactly matches the `issuer` field in your IdP's discovery
  document (`/.well-known/openid-configuration`).
- **"Redirect URI mismatch"**: Ensure `OIDC_REDIRECT_URL` is exactly the same as registered in the IdP.
