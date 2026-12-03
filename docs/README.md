# Txlog Server Documentation

The Txlog Server documentation has four types of documents.

## 📚 Documentation Index

### 1. Tutorials (Learning-oriented)

_Start here if you are new to the project._

- **[Getting Started](tutorials/getting-started.md)**: Install the server on your computer.
- **[Your First API Request](tutorials/first-api-request.md)**: Use the API for the first time.

### 2. How-to Guides (Task-oriented)

_Step-by-step guides to achieve specific goals._

#### Authentication & Security

- **[Configure OIDC Authentication](how-to/configure-oidc.md)**: Connect to Google, Keycloak or a different provider.
- **[Configure LDAP Authentication](how-to/configure-ldap.md)**: Connect with Active Directory or OpenLDAP, with or
  without a service account.
- **[Discover LDAP Filters](how-to/discover-ldap-filters.md)**: Find the correct filters for your directory.
- **[Manage API Keys](how-to/manage-api-keys.md)**: Create and revoke the keys of the agents.
- **[Secure a Deployment](how-to/secure-deployment.md)**: TLS, cookies and the reverse proxy in front of the server.

#### Operations

- **[Configure Data Retention](how-to/configure-data-retention.md)**: Set how long the server keeps the executions.
- **[Manage OSV Vulnerabilities](how-to/manage-osv-vulnerabilities.md)**: Update the vulnerability data, or build it
  again.
- **[Search and Filter Assets](how-to/search-and-filter-assets.md)**: Use the search and the filters of the dashboard.
- **[Configure Topology Templates](how-to/configure-topology-templates.md)**: Put assets into environments, services and
  pods.
- **[Manage Inactive Servers](how-to/manage-inactive-servers.md)**: Remove assets that do not send data.
- **[Run Database Migrations](how-to/run-migrations.md)**: Apply the changes of the database schema.
- **[Deploy to Kubernetes](how-to/deploy-kubernetes.md)**: Use a basic deployment manifest.

#### Reports

- **[Detect Transaction Anomalies](how-to/detect-anomalies.md)**: Find unusual transactions.

#### Development

- **[Add a New Endpoint](how-to/add-endpoint.md)**: Add an endpoint to the API.
- **[Run Tests](how-to/run-tests.md)**: Run the test suite.

### 3. Reference (Information-oriented)

_Technical descriptions and specifications._

#### System

- **[API Reference](reference/api-reference.md)**: The endpoints of the API.
- **[Database Schema](reference/database-schema.md)**: The tables and their columns.
- **[Environment Variables](reference/environment-variables.md)**: All the configuration variables.

#### LDAP Specifics

- **[LDAP Configuration](reference/ldap-configuration.md)**: The LDAP variables, and the filters for each directory
  server.
- **[LDAP Error Codes](reference/ldap-error-codes.md)**: The meaning of each error code, such as 32, 49 and 50.

### 4. Explanation (Understanding-oriented)

_Background knowledge and design decisions._

#### Architecture

- **[System Architecture](explanation/architecture.md)**: The components of the system and its design decisions.
- **[OSV Integration Details](explanation/osv-integration.md)**: How the server gets the vulnerability data and
  calculates the scores.
- **[Data Model](explanation/data-model.md)**: The entities and their relations.

#### Deep Dives

- **[Topology Matching Engine](explanation/topology-matching-engine.md)**: How a hostname becomes an environment, a
  service and a pod.
- **[LDAP Authentication](explanation/ldap-authentication.md)**: How the sign-in operates, and when a service account is
  necessary.
- **[Testing Strategy](explanation/testing-strategy.md)**: The structure of the test suite, and the reasons for it.

---

## 🛠️ Tools & Scripts

The `scripts/` directory has a script for administrators:

- **[ldap-discovery.sh](../scripts/ldap-discovery.sh)**: Shows the structure of your LDAP server and tests the filters.

## 🔌 API Documentation (Swagger)

To see the API documentation, start the server and open `http://localhost:8080/swagger/index.html`.

- **Source**: `docs/docs.go`. The `swag` tool generates it from the comments in the code.
- **Update**: Run `make doc`.

---

## 🤝 Contributing

When you add a function, update its documentation. Write the text in Simplified Technical English (ASD-STE100). Make
sure that `markdownlint` shows no errors.
