# How to Configure a Secure Deployment

In production, put Txlog Server behind a reverse proxy that uses TLS (for example, HAProxy, Nginx or Traefik). The
server itself uses only HTTP.

## Keep the Secure Cookies

The server gives its cookies the `Secure` attribute. With this attribute, a browser does not send the cookies on an HTTP
connection. Only the debug mode removes the attribute, for local tests.

In production, do not set `GIN_MODE`, or set it to this value:

```bash
GIN_MODE=release
```

> [!IMPORTANT]
> Users must open the server through `https://`. On an HTTP connection, the browser rejects the session cookie. The user
> then cannot sign in, and the page does not show an error.

## Configure the Reverse Proxy

The proxy must receive the TLS connections and send the requests to the server.

The server does not read the `X-Forwarded-*` headers. As a result, its log shows the address of the proxy and not the
address of the client. To know the address of the client, keep the access log of the proxy.

If you use OIDC, set `OIDC_REDIRECT_URL` to the public address (for example, `https://txlog.company.com/auth/callback`).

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

## TLS Connections to Identity Providers

The server connects to an OIDC provider or an LDAP server to authenticate users. It always examines the TLS certificate
of these connections. You cannot disable this.

If the provider uses a private CA or a self-signed certificate, the authentication fails with a certificate error. To
correct this, add the certificate to the trusted certificates of the Txlog Server host or container.
