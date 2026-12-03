# How to Configure a Secure Deployment

In production, place the Txlog server behind a reverse proxy (like HAProxy,
Nginx, or Traefik) that handles TLS termination. The server itself only speaks
HTTP.

## Keep Secure Cookies On

The server marks its cookies as `Secure`, so browsers never send them over
unencrypted HTTP. Only debug mode turns this off, to allow local tests over
HTTP.

Leave `GIN_MODE` unset in production, or set it explicitly:

```bash
GIN_MODE=release
```

> [!IMPORTANT]
> With `Secure` cookies, users must reach the server through `https://`. Over
> plain HTTP the browser discards the session cookie and the sign-in appears to
> do nothing.

## Reverse Proxy Configuration

The proxy only has to terminate TLS and forward the requests. The server does
not read `X-Forwarded-*` headers, so the client address in its logs is the
proxy's. Keep the proxy's access log if you need the original one.

If you use OIDC, `OIDC_REDIRECT_URL` must be the public address, such as
`https://txlog.company.com/auth/callback`.

### HAProxy Example

```haproxy
frontend https_front
    bind *:443 ssl crt /etc/ssl/certs/txlog.pem
    default_backend txlog_backend

backend txlog_backend
    server txlog1 127.0.0.1:8080 check
```

### Nginx Example

```nginx
server {
    listen 443 ssl;
    server_name txlog.company.com;

    ssl_certificate /etc/ssl/certs/txlog.crt;
    ssl_certificate_key /etc/ssl/private/txlog.key;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
    }
}
```

## Internal TLS Verification

The server communicates with external Identity Providers (OIDC or LDAP) to
authenticate users. To prevent Man-In-The-Middle (MITM) attacks, the Txlog
server **strictly enforces TLS certificate verification** for all outbound
authentication connections.

- There are no "skip verify" bypass flags available in the configuration.
- If your internal LDAP or OIDC server uses a self-signed certificate or a
  private Certificate Authority (CA), you must add that CA to the trusted
  certificate store of the operating system or container running the Txlog
  server.

If the CA is not trusted by the host running Txlog, authentication will fail
with a certificate validation error.
