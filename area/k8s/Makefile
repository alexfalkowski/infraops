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

# Compare pinned chart versions with the latest stable releases.
outdated:
	@helmfile --quiet repos
	@helm search repo --output json | jq -er --argjson releases "$$(helmfile list --skip-charts --output json)" -f lib/outdated.jq

# Refresh helmfile.lock from the pinned chart versions.
dep:
	@helmfile deps

# Install or upgrade all add-ons with Helmfile.
setup:
	@helmfile sync

# Generate or replace the self-signed ingress certificate and private key.
generate-ingress-cert:
	@./contour/certificate generate "$$keys_dir"

# Create or replace the ingress TLS Secret in lean.
create-ingress-cert:
	@./contour/certificate "$$keys_dir"

# Show Envoy's public load-balancer address for Cloudflare DNS.
contour-address:
	@kubectl get service contour-release-envoy --namespace contour -o wide

# List all pods.
pods:
	@kubectl get pods --all-namespaces
