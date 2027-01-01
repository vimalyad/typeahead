# Typeahead delivery

The container and Kubernetes configurations use the same Java services and React application as the [original search stack](https://github.com/vimalyad/typeahead/tree/fcf6e9c42084cb049353726e003441e7d6cf0827). Run commands from the repository root.

The deploy Spring profile uses one Redis node, a 1,000-query index and shorter cache lifetimes. The original root Compose file retains three Redis nodes and a 300,000-query limit.

## Local containers

Use a fresh database volume for the query management migration. Set a unique URL-safe password in a private environment file. Stop the original Compose stack before using the same ports.

~~~bash
cp .env.example .env
# Set DATABASE_PASSWORD before continuing.
docker compose --env-file .env -f deploy/compose.yaml up --build -d
docker compose --env-file .env -f deploy/compose.yaml ps
~~~

Open http://localhost:3000 and try creating a query, changing its count and refreshing the page. Remove the containers with the same Compose options and the down command.

## Cluster deployment

1. Build and publish the ingestion, suggestion and frontend images through the [delivery workflow](../.github/workflows/ci.yml). Verify access to all three images before deployment.
2. Select an isolated Kubernetes context. Review [bootstrap.sh](../scripts/bootstrap.sh) before creating the namespace and database secret.
3. Run `helm lint deploy/helm` and inspect a render with `helm template typeahead deploy/helm -n typeahead`. Set imageTag and version to the published commit SHA in [the release values](gitops/values.yaml). The initial local tag is a placeholder.
4. Choose Helm **or** the [Argo CD application](gitops/application.yaml) to manage the release. Argo CD can prune resources. Use a dedicated namespace.
5. Review the [monitoring chart](monitoring/) for dashboard and scrape settings. The [Terraform configuration](terraform/) creates billable AWS resources and requires separate review.

These configurations target a fresh environment. Existing installations require a migration plan for renamed resources and persistent volumes.
