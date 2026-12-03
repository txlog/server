# How to Deploy to Kubernetes

This guide gives a basic manifest to deploy Txlog Server to a Kubernetes cluster.

## Prerequisites

- You have a Kubernetes cluster.
- `kubectl` can connect to the cluster.
- The cluster can connect to a PostgreSQL database.

## Deployment Manifest

Save this content as `txlog-server.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: txlog-server
spec:
  replicas: 2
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
          env:
            - name: INSTANCE
              value: "Production Cluster"
            - name: LOG_LEVEL
              value: "INFO"
            - name: PGSQL_HOST
              value: "postgres-service" # Replace with your DB host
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
              value: "require" # "disable" if your database has no TLS
            # Add OIDC, LDAP or CRON_* variables here if needed
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 10
            periodSeconds: 15
---
apiVersion: v1
kind: Service
metadata:
  name: txlog-server
spec:
  selector:
    app: txlog-server
  ports:
    - protocol: TCP
      port: 80
      targetPort: 8080
  type: ClusterIP
```

All other variables are optional. See the [environment variables reference](../reference/environment-variables.md).

## Steps to Deploy

1. Create the secret for the database password:

   ```bash
   kubectl create secret generic txlog-secrets --from-literal=db-password='your_actual_password'
   ```

2. Apply the manifest:

   ```bash
   kubectl apply -f txlog-server.yaml
   ```

3. Make sure that the pods run:

   ```bash
   kubectl get pods -l app=txlog-server
   ```

## Access from Outside the Cluster

Usually, an Ingress gives access to the server from outside the cluster. This is an example:

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: txlog-ingress
spec:
  rules:
    - host: txlog.example.com
      http:
        paths:
          - path: /
            pathType: Prefix
            backend:
              service:
                name: txlog-server
                port:
                  number: 80
```
