# How to Configure OIDC Authentication

This guide shows how to configure OpenID Connect (OIDC) authentication for Txlog Server. Then users can sign in with
your identity provider (for example, Google, Keycloak or Okta).

## Prerequisites

- You have an OIDC identity provider.
- You have a client ID and a client secret from the provider.
- The provider has the redirect URL of your server: `https://<your-server-domain>/auth/callback`. For local development,
  the URL is `http://localhost:8080/auth/callback`.

## Configuration Steps

1. Open your `.env` file (or the configuration of your deployment).

2. Set the OIDC variables:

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

   > [!IMPORTANT]
   > Txlog Server always examines the TLS certificate of the `OIDC_ISSUER_URL`. You cannot disable this. Make sure that
   > the certificate is valid and that the Txlog Server host trusts it.

3. Restart the server.

4. Open the sign-in page (`/login`).

5. Click the OIDC button and sign in.

## Accounts That Also Sign In Through LDAP

The server identifies an OIDC user by the subject (`sub`) from the provider.

On the first OIDC sign-in, an account with the same email can exist (for example, from LDAP). The server links the user
to this account only if the provider marks the email as verified (`email_verified`). If not, the sign-in fails and the
page shows that the provider did not verify the email.

This rule protects the accounts. Without it, a person can enter the email of a different user at a provider that does
not verify it.

## Troubleshooting

- **"Issuer URL mismatch"**: Make sure that `OIDC_ISSUER_URL` is the same as the `issuer` field in the discovery
  document of the provider (`/.well-known/openid-configuration`).
- **"Redirect URI mismatch"**: Make sure that `OIDC_REDIRECT_URL` is the same as the URL in the provider.
