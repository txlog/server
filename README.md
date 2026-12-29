# Transaction Log Server

<!-- markdownlint-disable MD033 MD013 -->
<p align="center">
  <p align="center">
    <img width="100" height="100" src="https://raw.githubusercontent.com/txlog/.github/refs/heads/main/profile/logbook.png" alt="The Logo">
  </p>
  <p align="center">
    <strong>Server to receive data from Txlog Agent</strong>
  </p>
  <p align="center">
    <a href="https://calver.org">
      <img src="https://img.shields.io/badge/CalVer-YY.0M.PATCH-22bfda.svg" alt="CalVer Format">
    </a>
    <a href="./CHANGELOG.md">
      <img src="https://img.shields.io/badge/changelog-Keep_a_Changelog_v1.1.0-E05735" alt="Keep a Changelog">
    </a>
    <a href="https://github.com/txlog/.github/blob/main/profile/CODE_OF_CONDUCT.md">
      <img src="https://img.shields.io/badge/Contributor%20Covenant-3.0-4baaaa.svg" alt="Contributor Covenant">
    </a>
    <br/>
    <a href="https://newreleases.io/github/txlog/server">
      <img src="https://newreleases.io/badge.svg" alt="NewReleases">
    </a>
    <a href="https://deepwiki.com/txlog/server">
      <img src="https://deepwiki.com/badge.svg" alt="Ask DeepWiki">
    </a>
  </p>
</p>

This repository contains the code for the Txlog Server.

![Alt](https://repobeats.axiom.co/api/embed/e7072dd27ed7e95ffffdca0b6b8b1b9b8a9687ed.svg "Repobeats analytics image")

## Installation

<details>
<summary>Docker</summary>

```bash
docker pull ghcr.io/txlog/server:main

docker run -d -p 8080:8080 \
  -e INSTANCE="Datacenter 001" \
  -e LOG_LEVEL=INFO \
  -e PGSQL_HOST=postgres.example.com \
  -e PGSQL_PORT=5432 \
  -e PGSQL_USER=txlog \
  -e PGSQL_DB=txlog \
  -e PGSQL_PASSWORD=your_db_password \
  -e PGSQL_SSLMODE=require \
  -e CRON_RETENTION_DAYS=7 \
  -e CRON_RETENTION_EXPRESSION="0 2 * * *" \
  -e CRON_STATS_EXPRESSION="0 * * * *" \
  -e CRON_OSV_EXPRESSION="0 4 * * *" \
  ghcr.io/txlog/server:main
```

</details>

<details>
<summary>Kubernetes</summary>

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: txlog-server
spec:
  replicas: 3
  selector:
    matchLabels:
      app: txlog-server
  template:
    metadata:
      labels:
        app: txlog-server
    spec:
      containers:
      - name: txlog-server
        image: ghcr.io/txlog/server:main
        ports:
        - containerPort: 8080
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
        env:
        - name: INSTANCE
          value: "Datacenter 001"
        - name: LOG_LEVEL
          value: "INFO"
        - name: PGSQL_HOST
          value: "postgres.example.com"
        - name: PGSQL_PORT
          value: "5432"
        - name: PGSQL_USER
          value: "txlog"
        - name: PGSQL_DB
          value: "txlog"
        - name: PGSQL_PASSWORD
          valueFrom:
            secretKeyRef:
              name: txlog-secrets
              key: db-password
        - name: PGSQL_SSLMODE
          value: "require"
        - name: CRON_RETENTION_DAYS
          value: "7"
        - name: CRON_RETENTION_EXPRESSION
          value: "0 2 * * *"
        - name: CRON_STATS_EXPRESSION
          value: "0 * * * *"
        - name: CRON_OSV_EXPRESSION
          value: "0 4 * * *"
```

</details>

## Image Signature Verification

The Docker images on `ghcr.io/txlog/server` have a digital signature from v1.19.1.
The signature comes from [Cosign](https://github.com/sigstore/cosign), a tool of the
[Sigstore](https://www.sigstore.dev/) project. With the signature, you can make sure
that an image is authentic and that nobody changed it.

<details>
<summary>Verify an Image</summary>

```bash
cosign verify \
  --key https://raw.githubusercontent.com/txlog/server/main/cosign.pub \
  ghcr.io/txlog/server:latest
```

If you have a clone of this repository, you can also use:

```bash
cosign verify \
  --key cosign.pub \
  ghcr.io/txlog/server:latest
```

If the signature is correct, `cosign` shows the digest of the image and the details of
the signature. If the signature is incorrect or missing, `cosign` shows an error.
</details>

## Development

To change this project, install or create these items:

<details>
<summary>Golang</summary>

```bash
wget https://go.dev/dl/go1.27.5.linux-amd64.tar.gz
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.27.5.linux-amd64.tar.gz
echo "export PATH=$PATH:/usr/local/go/bin" >> ~/.bashrc
source ~/.bashrc
rm go1.27.5.linux-amd64.tar.gz
```

</details>

<details>
<summary>Swaggo</summary>

```bash
curl -fsSL https://install.rda.run/swaggo/swag@latest! | bash
```

</details>

<details>
<summary>Air</summary>

```bash
curl -fsSL https://install.rda.run/air-verse/air@latest! | bash
```

</details>

<details>
<summary>A `.env` file</summary>

```bash
INSTANCE=Development environment
LOG_LEVEL=DEBUG
GIN_MODE=debug
PGSQL_HOST=127.0.0.1
PGSQL_PORT=5432
PGSQL_USER=postgres
PGSQL_DB=txlog
PGSQL_PASSWORD=your_db_password
PGSQL_SSLMODE=require
CRON_RETENTION_DAYS=1
CRON_RETENTION_EXPRESSION=0 2 * * *
CRON_STATS_EXPRESSION=0 * * * *
CRON_OSV_EXPRESSION=0 4 * * *

# OIDC Authentication (Optional)
OIDC_ISSUER_URL=https://id.example.com
OIDC_CLIENT_ID=your_oidc_client_id
OIDC_CLIENT_SECRET=your_oidc_client_secret
OIDC_REDIRECT_URL=https://txlog.example.com/auth/callback

# LDAP Authentication (Optional)
LDAP_HOST=ldap.example.com
LDAP_PORT=389
LDAP_USE_TLS=false
LDAP_BIND_DN=cn=admin,dc=example,dc=com
LDAP_BIND_PASSWORD=your_bind_password
LDAP_BASE_DN=ou=users,dc=example,dc=com
LDAP_USER_FILTER=(uid=%s)
LDAP_ADMIN_GROUP=cn=admins,ou=groups,dc=example,dc=com
LDAP_VIEWER_GROUP=cn=viewers,ou=groups,dc=example,dc=com
LDAP_GROUP_FILTER=(member=%s)
```

</details>

<details>
<summary>UI & CSS</summary>

The UI uses [Kumo UI](https://kumo-ui.com/) and [Tailwind CSS v4](https://tailwindcss.com/).
Install `npm`, and then run:

```bash
npm install
```

The source CSS is in `static/css/input.css`. The compiled output is `static/css/style.css`.

</details>

### Authentication Configuration

Txlog Server supports these authentication modes:

1. **No authentication** (default): Do not set the OIDC variables or the LDAP
   variables.
2. **OIDC authentication**: Set the OIDC variables.
3. **LDAP authentication**: Set the LDAP variables.
4. **OIDC and LDAP**: Set all the variables. Users then select the method when they
   sign in.

<details>
<summary>LDAP Configuration Details</summary>

- **LDAP_HOST** (mandatory): LDAP server hostname
- **LDAP_PORT**: LDAP server port (default: 389 for LDAP, 636 for LDAPS)
- **LDAP_USE_TLS**: `true` to connect with TLS (default: `false`)
- **LDAP_BIND_DN** (optional): DN of the service account
- **LDAP_BIND_PASSWORD** (optional): Password of the service account
- **LDAP_BASE_DN** (mandatory): DN of the subtree that contains the users
- **LDAP_USER_FILTER**: Filter that finds a user (default: `(uid=%s)`). The username
  replaces `%s`.
- **LDAP_ADMIN_GROUP**: DN of the group with full admin access
- **LDAP_VIEWER_GROUP**: DN of the group with read-only access
- **LDAP_GROUP_FILTER**: Filter that finds the members of a group (default:
  `(member=%s)`). The DN of the user replaces `%s`.

**Groups**: You must set `LDAP_ADMIN_GROUP`, `LDAP_VIEWER_GROUP` or the two variables.
Only the members of these groups can sign in.

**Service account**: If you do not set `LDAP_BIND_DN` and `LDAP_BIND_PASSWORD`:

- The server searches for users with an anonymous bind. This works with OpenLDAP.
- The server reads the groups with the session of the user.

Active Directory usually refuses anonymous searches. In this case, you must use a
service account.

</details>

### Development commands

The `Makefile` has the commands for development. To see all the commands, run `make`.

- `make run`: start the development server with Air
- `make css`: build the Tailwind CSS (minified)
- `make build`: build the CSS and the production binary
- `make clean`: remove the binaries
- `make doc`: generate the Swagger documentation from the comments in the code

When you change a file, Air builds the CSS and the server again.

The address of the server is <http://localhost:8080>. The address of the Swagger
documentation is <http://localhost:8080/swagger/index.html>.

## Contributing

1. Fork it (<https://github.com/txlog/server/fork>)
2. Create your feature branch (`git checkout -b my-new-feature`)
3. Commit your changes (`git commit -am 'Add some feature'`)
4. Push to the branch (`git push origin my-new-feature`)
5. Create a new Pull Request

<!-- markdownlint-enable MD033 MD013 -->
