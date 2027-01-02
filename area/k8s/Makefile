include ../../bin/build/make/help.mak

override export keys_dir := $(value keys_dir)
override export namespace := $(value namespace)

# Save kubeconfig.
save-config:
	@doctl kubernetes cluster kubeconfig save lean-thoughts

# Create a namespace with namespace=<name>.
create-namespace:
	@./namespace create "$$namespace"

# Delete the namespace specified by namespace=<name>, including all its resources.
delete-namespace:
	@./namespace delete "$$namespace"

# Delete add-on namespaces.
delete:
	@kubectl delete namespaces contour circleci metrics-server

# Set up Helm repos and install add-ons.
setup: add-helm-repos update-helm-repos install-helm

# Add Helm repos.
add-helm-repos:
	@helm repo add contour https://projectcontour.github.io/helm-charts/
	@helm repo add circleci https://circleci-public.github.io/cci-k8s-release-agent
	@helm repo add metrics-server https://kubernetes-sigs.github.io/metrics-server/

# Update Helm repos.
update-helm-repos:
	@helm repo update

# Install the CircleCI release agent.
install-circleci:
	@helm upgrade --install circleci-release circleci/circleci-release-agent --set tokenSecret.token=$(CIRCLECI_K8S_TOKEN) --create-namespace --namespace circleci --set managedNamespaces="{lean}" --set rbac.clusterRoles=false --version 1.8.2 -f circleci/values.yaml --wait --timeout 5m

# Install metrics server.
install-metrics-server:
	@helm upgrade --install metrics-server-release metrics-server/metrics-server --create-namespace --namespace metrics-server --version 3.14.0 --wait --timeout 5m

# Generate or replace the self-signed ingress certificate and private key.
generate-ingress-cert:
	@./contour/certificate generate "$$keys_dir"

# Create or replace the ingress TLS Secret in lean.
create-ingress-cert:
	@./contour/certificate "$$keys_dir"

# Install Contour and Envoy.
install-contour:
	@helm upgrade --install contour-release contour/contour --namespace contour --create-namespace --version 0.10.0 -f contour/values.yaml --wait --timeout 5m

# Render the pinned Contour chart without changing the cluster.
render-contour:
	@helm template contour-release contour/contour --namespace contour --version 0.10.0 -f contour/values.yaml

# Show Envoy's public load-balancer address for Cloudflare DNS.
contour-address:
	@kubectl get service contour-release-envoy --namespace contour -o wide

# Install Helm add-ons.
install-helm: install-circleci install-metrics-server install-contour

# List all pods.
pods:
	@kubectl get pods --all-namespaces
