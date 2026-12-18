# VERSION defines the project version for the bundle.
# Update this value when you upgrade the version of your project.
# To re-generate a bundle for another specific version without changing the standard setup, you can:
# - use the VERSION as arg of the bundle target (e.g make bundle VERSION=0.0.2)
# - use environment variables to overwrite this value (e.g export VERSION=0.0.2)
VERSION ?= 0.32.0

# PR_NUMBER selects the images built by CI for a pull request (repository suffix -pr, tag 0.0.0-pr-<number>).
# Set it to a number, or to "auto" to look up the PR of the current branch with the gh CLI.
# When unset (or no PR is found), the regular images with the latest tag are used.
PR_NUMBER ?=
ifeq ($(PR_NUMBER),auto)
override PR_NUMBER := $(shell command -v gh >/dev/null 2>&1 && gh pr view --json number -q .number 2>/dev/null)
endif
IMAGE_SUFFIX ?= $(if $(PR_NUMBER),-pr)
IMAGE_TAG ?= $(if $(PR_NUMBER),$(CHART_VERSION)-pr-$(PR_NUMBER),latest)

# The tag matches the PR chart version, so the development chart uses these images by default.
CHART_VERSION ?= $(shell sed -nE 's/^version: *//p' chart/Chart.yaml)

# Image REPOSITORY_URL to use all building/pushing image targets
REPO ?= ghcr.io/chantico-project/images/chantico$(IMAGE_SUFFIX)
TAG ?= $(IMAGE_TAG)
IMG ?= $(REPO):$(TAG)
CHANTICO_DATA_PATH ?= .chantico-persistent-volume
CHANTICO_PERSISTENT_VOLUME_CLAIM_NAME ?= chantico-persistent-volume-claim
CHANTICO_NAMESPACE ?= chantico
VISUALISATION_WEBAPP_REPOSITORY ?= ghcr.io/chantico-project/images/chantico-visualisation-webapp$(IMAGE_SUFFIX)
VISUALISATION_WEBAPP_TAG ?= $(IMAGE_TAG)
VISUALISATION_WEBAPP_IMG ?= $(VISUALISATION_WEBAPP_REPOSITORY):$(VISUALISATION_WEBAPP_TAG)

# Directory of the webhook server certificates of a controller run with `make run`.
CHANTICO_WEBHOOK_CERT_DIR ?= .chantico-webhook-certs
# Address at which the kind cluster reaches the controller run with `make run`: host.docker.internal as resolved by the
# kind node (Docker Desktop), otherwise the IPv4 gateway of the kind network (Docker Engine).
KIND_HOST_ADDRESS ?= $(firstword $(shell docker exec $(KIND_CLUSTER_NAME)-control-plane getent ahostsv4 host.docker.internal) \
	$(shell docker network inspect kind -f '{{range .IPAM.Config}}{{if eq (len (split .Gateway ":")) 1}}{{.Gateway}} {{end}}{{end}}'))

SNMP_MOCK_TAG ?= $(IMAGE_TAG)
SNMP_MOCK_REPOSITORY ?= ghcr.io/chantico-project/images/chantico-snmp-mock$(IMAGE_SUFFIX)
SNMP_MOCK_IMAGE ?= $(SNMP_MOCK_REPOSITORY):$(SNMP_MOCK_TAG)
VM_ATTRIBUTION_MOCK_TAG ?= $(IMAGE_TAG)
VM_ATTRIBUTION_MOCK_REPOSITORY ?= ghcr.io/chantico-project/images/chantico-vm-attribution-mock$(IMAGE_SUFFIX)
VM_ATTRIBUTION_MOCK_IMAGE ?= $(VM_ATTRIBUTION_MOCK_REPOSITORY):$(VM_ATTRIBUTION_MOCK_TAG)

# Name of the kind cluster created by cluster-up, and the kube context it produces.
KIND_CLUSTER_NAME ?= kind
KIND_KUBE_CONTEXT ?= kind-$(KIND_CLUSTER_NAME)

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif

# CONTAINER_TOOL defines the container tool to be used for building images.
# Be aware that the target commands are only tested with Docker which is
# scaffolded by default. However, you might want to replace it to use other
# tools. (i.e. podman)
CONTAINER_TOOL ?= docker

# kind_load loads an image into a kind cluster.
# This works for multi-arch images, avoiding exporting platforms whose blobs are
# not present locally. Instead, only the host platform is saved and loaded.
HOST_ARCH ?= $(shell go env GOARCH)
define kind_load
$(CONTAINER_TOOL) save --platform linux/$(HOST_ARCH) $(1) | $(KIND) load image-archive /dev/stdin --name $(2)
endef

# Setting SHELL to bash allows bash commands to be executed by recipes.
# Options are set to exit when a recipe line exits non-zero or a piped command fails.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

.PHONY: all
all: build

##@ General

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by '##@' and the
# target descriptions by '##'. The awk command is responsible for reading the
# entire set of makefiles included in this invocation, looking for lines of the
# file as xyz: ## something, and then pretty-format the target and help. Then,
# if there's a line with ##@ something, that gets pretty-printed as a category.
# More info on the usage of ANSI control characters for terminal formatting:
# https://en.wikipedia.org/wiki/ANSI_escape_code#SGR_parameters
# More info on the awk command:
# http://linuxcommand.org/lc3_adv_awk.php

.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: manifests
manifests: controller-gen ## Generate WebhookConfiguration, ClusterRole and CustomResourceDefinition objects.
	$(CONTROLLER_GEN) rbac:roleName=manager-role crd webhook paths="./..." output:crd:artifacts:config=config/crds/bases

.PHONY: generate
generate: controller-gen ## Generate code containing DeepCopy, DeepCopyInto, and DeepCopyObject method implementations.
	$(CONTROLLER_GEN) object:headerFile="hack/boilerplate.go.txt" paths="./..."

.PHONY: fmt
fmt: ## Run go fmt against code.
	go fmt ./...

.PHONY: vet
vet: ## Run go vet against code.
	go vet ./...

.PHONY: test
test: manifests generate ## Run tests.
	go test ./internal/... -coverprofile cover.out

.PHONY: test-report
test-report: gotestsum gocover-cobertura ## Run tests with a JSON report and Cobertura coverage, as in CI.
	$(GOTESTSUM) --jsonfile report.json --format testname -- -v -coverprofile=coverage.out ./internal/...
	go tool cover -func coverage.out
	$(GOCOVER_COBERTURA) < coverage.out > coverage.xml
	# Strip module prefix so paths are repo-relative and survive truncation better
	sed -i 's#filename="chantico/#filename="#' coverage.xml

# Utilize Kind or modify the e2e tests to load the image locally, enabling compatibility with other vendors.
.PHONY: test-e2e  ## Run the e2e tests against a Kind k8s instance that is spun up.
test-e2e:
	go test ./test/e2e/ -v -ginkgo.v

.PHONY: lint
lint: golangci-lint ## Run golangci-lint linter
	$(GOLANGCI_LINT) run

.PHONY: lint-fix
lint-fix: golangci-lint ## Run golangci-lint linter and perform fixes
	$(GOLANGCI_LINT) run --fix

##@ Cluster management

.PHONY: cluster-create-mount
cluster-create-mount: ## Create data path for volume mount (this is sometimes needed for daemon based setups, so the folder is owned by the user, rather than root)
	mkdir $(CHANTICO_DATA_PATH) || true

.PHONE: cluster-delete-mount
cluster-delete-mount: ## Remove data path for volume mount
	rm -rf $(CHANTICO_DATA_PATH) || true

.PHONY: cluster-up
cluster-up: kind cluster-create-mount ## Create Kind cluster
	$(KIND) create cluster --config ./dev/kind-config.yaml


.PHONY: cluster-down
cluster-down: kind ## Delete Kind cluster
	$(KIND) delete cluster || true

.PHONY: cluster-clean
cluster-clean: cluster-down cluster-delete-mount ## Delete Kind cluster and volume mount

.PHONY: cluster-configure
cluster-configure: sync-deployment-crds ## Configure cluster with namespace and helm installation
# 	idempotent function to create namespace
	$(KUBECTL) create namespace $(CHANTICO_NAMESPACE) --dry-run=client -o yaml | $(KUBECTL) apply -f -
# 	PersistentVolume is only used in the local development environment
	$(KUBECTL) apply -f ./dev/k8s/pv.yaml
# 	idempotent helm installation
	helm dependency build ./chart/
	helm upgrade --install chantico ./chart/ \
		--namespace $(CHANTICO_NAMESPACE) \
		-f ./dev/values.yaml \
		--set podSecurityContext.runAsUser="$(shell id -u)" \
		--set podSecurityContext.runAsGroup="$(shell id -g)" \
		--set podSecurityContext.fsGroup="$(shell id -g)" \
		--set global.persistentVolumeClaimName=$(CHANTICO_PERSISTENT_VOLUME_CLAIM_NAME) \
		--set visualisationWebapp.image.registry="" \
		--set visualisationWebapp.image.repository="$(VISUALISATION_WEBAPP_REPOSITORY)" \
		--set visualisationWebapp.image.tag="$(VISUALISATION_WEBAPP_TAG)" \
		--set controller.hostAddress="$(KIND_HOST_ADDRESS)"

CHANTICO_WEBHOOK_CERT_FILES = $(addprefix $(CHANTICO_WEBHOOK_CERT_DIR)/,tls.crt tls.key ca.crt)

.PHONY: cluster-webhook-certs $(CHANTICO_WEBHOOK_CERT_FILES)
cluster-webhook-certs: $(CHANTICO_WEBHOOK_CERT_FILES) ## Copy the webhook server certificates from the cluster to CHANTICO_WEBHOOK_CERT_DIR.

$(CHANTICO_WEBHOOK_CERT_FILES): $(CHANTICO_WEBHOOK_CERT_DIR)/%:
	mkdir -p $(@D)
	-$(KUBECTL) get secret chantico-webhook-server-cert -n $(CHANTICO_NAMESPACE) -o go-template='{{index .data "$*" | base64decode}}' > $@
.PHONY: cluster-load-visualisation-webapp
cluster-load-visualisation-webapp: kind ## Load the visualisation webapp image into the Kind cluster.
	$(call kind_load,$(VISUALISATION_WEBAPP_IMG),$(KIND_CLUSTER_NAME))

.PHONY: cluster-load-mock-images
cluster-load-mock-images: ## Load the SNMP and VM attribution mock images into the Kind cluster.
	$(call kind_load,$(SNMP_MOCK_IMAGE_LOCAL),$(KIND_CLUSTER_NAME))
	$(call kind_load,$(VM_ATTRIBUTION_MOCK_IMAGE_LOCAL),$(KIND_CLUSTER_NAME))

.PHONY: cluster-mocks
cluster-mocks: cluster-load-mock-images ## Apply the mock deployments and services.
	$(KUBECTL) apply -n $(CHANTICO_NAMESPACE) -f dev/k8s/snmp-mock-deployment.yaml
	$(KUBECTL) apply -n $(CHANTICO_NAMESPACE) -f dev/k8s/snmp-mock-service.yaml
	$(KUBECTL) apply -n $(CHANTICO_NAMESPACE) -f dev/k8s/snmp-mock-2-deployment.yaml
	$(KUBECTL) apply -n $(CHANTICO_NAMESPACE) -f dev/k8s/snmp-mock-2-service.yaml
	$(KUBECTL) apply -n $(CHANTICO_NAMESPACE) -f dev/k8s/vm-attribution-mock-deployment.yaml
	$(KUBECTL) apply -n $(CHANTICO_NAMESPACE) -f dev/k8s/vm-attribution-mock-service.yaml

.PHONY: cluster-mock-resources
cluster-mock-resources: ## Apply the sample configurations for the mocks
	$(KUBECTL) apply -n $(CHANTICO_NAMESPACE) -f config/samples/chantico_v1alpha1_measurementdevice_mock.yaml
	$(KUBECTL) apply -n $(CHANTICO_NAMESPACE) -f config/samples/chantico_v1alpha1_physicalmeasurement_mock.yaml
	$(KUBECTL) apply -n $(CHANTICO_NAMESPACE) -f config/samples/chantico_v1alpha1_datacenterresource.yaml

.PHONY: cluster-mibs
cluster-mibs: ## Copy MIBs to volume. Not tested: maybe we need to wait for the mibs directory to be created?
	mkdir -p $(CHANTICO_DATA_PATH)/snmp/mibs/
	cp dev/mibs/* $(CHANTICO_DATA_PATH)/snmp/mibs/

.PHONY: cluster-dev-reset
cluster-dev-reset: cluster-clean cluster-up cluster-configure cluster-mibs cluster-mocks cluster-mock-resources 
	@echo "Cluster development environment has been reset."

##@ Build

.PHONY: build
build: manifests generate ## Build manager binary.
	go build -o bin/manager cmd/operator/main.go

.PHONY: run
run: manifests generate cluster-webhook-certs ## Run a controller from your host.
	go run ./cmd/operator/main.go --webhook-cert-dir=$(CHANTICO_WEBHOOK_CERT_DIR)

# The docker-build* targets build images with docker buildx bake using the targets in docker-bake.hcl.
# ARCH optionally sets comma-separated target architectures (i.e. make docker-build ARCH=arm64).
# When ARCH is empty, images are built for the host architecture
ARCH ?=
BAKE = $(if $(ARCH),IMAGE_ARCH=$(ARCH) )$(CONTAINER_TOOL) buildx bake

.PHONY: docker-pull
docker-pull: ## Pull docker image with the manager.
	$(CONTAINER_TOOL) pull ${IMG}

.PHONY: docker-build
docker-build: ## Build docker image with the manager.
	$(BAKE) controller --load --set controller.tags=${IMG}

.PHONY: docker-pull-visualisation-webapp
docker-pull-visualisation-webapp: ## Pull docker image with the visualisation webapp.
	$(CONTAINER_TOOL) pull $(VISUALISATION_WEBAPP_IMG)

.PHONY: docker-build-visualisation-webapp
docker-build-visualisation-webapp: ## Build docker image with the visualisation webapp.
	$(BAKE) visualisation-webapp --load --set visualisation-webapp.tags=$(VISUALISATION_WEBAPP_IMG)

SNMP_MOCK_IMAGE_LOCAL ?= chantico-snmp-mock:latest
VM_ATTRIBUTION_MOCK_IMAGE_LOCAL ?= chantico-vm-attribution-mock:latest

.PHONY: docker-pull-mocks
docker-pull-mocks: ## Pull docker images with the SNMP and VM attribution mocks.
	$(CONTAINER_TOOL) pull $(SNMP_MOCK_IMAGE)
	$(CONTAINER_TOOL) tag $(SNMP_MOCK_IMAGE) $(SNMP_MOCK_IMAGE_LOCAL)
	$(CONTAINER_TOOL) pull $(VM_ATTRIBUTION_MOCK_IMAGE)
	$(CONTAINER_TOOL) tag $(VM_ATTRIBUTION_MOCK_IMAGE) $(VM_ATTRIBUTION_MOCK_IMAGE_LOCAL)

.PHONY: docker-build-mocks
docker-build-mocks: ## Build docker images with the SNMP and VM attribution mocks.
	$(BAKE) mocks --load \
		--set snmp-mock.tags=$(SNMP_MOCK_IMAGE_LOCAL) \
		--set vm-attribution-mock.tags=$(VM_ATTRIBUTION_MOCK_IMAGE_LOCAL)

HELM_CHART_DIR ?= chart
GHCR_HELM_REPO ?= oci://ghcr.io/chantico-project/charts

.PHONY: helm-package
helm-package: sync-deployment-crds ## Package Helm chart.
	helm dependency build $(HELM_CHART_DIR)
	helm package $(HELM_CHART_DIR)

.PHONY: helm-push
helm-push: helm-package ## Package and push Helm chart to GHCR.
	helm push chantico-$(VERSION).tgz $(GHCR_HELM_REPO)

# Defaults for running the dry run locally; CI sets these itself. The commit must be pushed.
GITHUB_REF ?= refs/heads/main
GITHUB_SHA ?= $(shell git rev-parse HEAD)

.PHONY: release-dry-run
release-dry-run: semantic-release ## Write next version and changelog to .version-unreleased and CHANGELOG-unreleased.md (needs GITHUB_TOKEN).
	GITHUB_REPOSITORY="$(GITHUB_REPOSITORY)" GITHUB_REF="$(GITHUB_REF)" GITHUB_SHA="$(GITHUB_SHA)" \
		$(SEMANTIC_RELEASE) --dry --version-file --changelog CHANGELOG-unreleased.md \
		--allow-no-changes --allow-initial-development-versions $(SEMANTIC_RELEASE_PLUGINS)

.PHONY: build-installer
build-installer: manifests generate kustomize ## Generate a consolidated YAML with CRDs and deployment.
	mkdir -p dist
	cd config/manager && $(KUSTOMIZE) edit set image controller=${IMG}
	$(KUSTOMIZE) build config/default > dist/install.yaml

##@ Docs

define DOCS_CHANGELOG_HEADER
---
title: "Changelog"
weight: 60
main:
  parent: technical
  weight: 50
---

endef
export DOCS_CHANGELOG_HEADER

GITHUB_REPOSITORY ?= chantico-project/chantico
REPOSITORY_URL := https://github.com/$(GITHUB_REPOSITORY)
DOCS_DIRECTORY ?= docs
DOCS_CHANGELOG_OUTPUT_PATH := $(DOCS_DIRECTORY)/content/technical/changelog.md
DOCS_PUBLIC := $(DOCS_DIRECTORY)/public
# The documentation runs at https://chantico-project.github.io/chantico, so 
# htmltest checks the /chantico/ links in a real subdirectory.
DOCS_SITE := $(DOCS_PUBLIC)/chantico
DOCS_PORT := 1313

.PHONY: docs-api
docs-api: doc2go ## Generate API reference with doc2go
	@echo "Generating api reference with doc2go..."
	@$(DOC2GO) -embed -highlight classes:monokai \
		-basename _index.html \
		-out $(DOCS_DIRECTORY)/content/technical/api \
		-frontmatter $(DOCS_DIRECTORY)/frontmatter.tmpl \
		-rel-link-style directory \
		-internal ./...

.PHONY: docs-changelog
docs-changelog: $(DOCS_CHANGELOG_OUTPUT_PATH) ## Generate changelog for docs

$(DOCS_CHANGELOG_OUTPUT_PATH): CHANGELOG.md
	@echo "Generating $(DOCS_CHANGELOG_OUTPUT_PATH)..."
	@echo "$$DOCS_CHANGELOG_HEADER" > $(DOCS_CHANGELOG_OUTPUT_PATH)
	@sed -E \
		-e "s|^## ([0-9]+\.[0-9]+\.[0-9]+)|## [\1]($(REPOSITORY_URL)/releases/tag/v\1)|" \
	    -e "s|\(([0-9a-f]{7,})\)|([\1]($(REPOSITORY_URL)/commit/\1))|" \
	    -e "s|\(#([1-9][0-9]+)\)|([#\1]($(REPOSITORY_URL)/issues/\1))|" \
		CHANGELOG.md >> $(DOCS_CHANGELOG_OUTPUT_PATH)

DOCS_RELEASES_OUTPUT_PATH := $(DOCS_DIRECTORY)/content/releases.md
DOCS_RELEASES_TAG ?= $(shell git describe --tags --abbrev=0)

.PHONY: docs-releases-page
docs-releases-page: ## Generate the releases page listing versions up to DOCS_RELEASES_TAG with links to their documentation
	@echo "Generating $(DOCS_RELEASES_OUTPUT_PATH)..."
	@{ \
		printf '%s\n' \
			'---' \
			'title: "Releases"' \
			'weight: 5' \
			'menus:' \
			'  main:' \
			'    name: "Releases"' \
			'    weight: 5' \
			'---' \
			'' \
			'[Latest Chantico documentation](./../../latest/)' \
			'' \
			'| Version | Release | Source | Documentation |' \
			'| ------- | ------- | ------ | ------------- |'; \
		started=0; \
		git for-each-ref --sort=-v:refname --format='%(refname:short)' 'refs/tags/v*' | \
		while read -r version; do \
			if [ "$$version" = "$(DOCS_RELEASES_TAG)" ]; then started=1; fi; \
			[ "$$started" = 1 ] || continue; \
			echo "| $$version | [release]($(REPOSITORY_URL)/releases/tag/$$version) | [source]($(REPOSITORY_URL)/tree/$$version) | [docs](./../../$$version/) |"; \
		done; \
	} > $(DOCS_RELEASES_OUTPUT_PATH)


.PHONY: docs-sources
docs-sources: docs-api docs-changelog ## Generate changelog and API references

.PHONY: docs-build
docs-build: docs-sources hugo ## Build the documentation with Hugo
	@echo "Building docs with Hugo..."
	rm -rf $(DOCS_PUBLIC)
	@$(HUGO) build --source $(DOCS_DIRECTORY) --destination $(abspath $(DOCS_SITE))

.PHONY: docs-build-full
docs-build-full: docs-sources docs-releases-page hugo ## Build the documentation with Hugo, including the releases page
	@$(HUGO) build --source $(DOCS_DIRECTORY) --baseURL "" $(if $(DOCS_HUGO_DESTINATION),--destination $(DOCS_HUGO_DESTINATION))

.PHONY: docs-serve-full
docs-serve-full: docs-build-full docs-serve-only ## Build including the releases page and run the documentation

.PHONY: docs-serve
docs-serve: docs-build docs-serve-only ## Build and run the documentation

.PHONY: docs-serve-only
docs-serve-only: hugo ## Run the documentation
	git submodule update --init
	$(HUGO) server serve --source $(DOCS_DIRECTORY) --port $(DOCS_PORT)

.PHONY: docs-test
docs-test: htmltest ## Run tests against documentation (requires documentation to be built)
	@$(HTMLTEST) -s -c .htmltest.yml $(DOCS_PUBLIC)

.PHONY: docs-sources-clean
docs-sources-clean: ## Remove generated documentation sources (API reference, changelog, releases page)
	rm -rf $(DOCS_DIRECTORY)/content/technical/api
	rm -f $(DOCS_CHANGELOG_OUTPUT_PATH) $(DOCS_RELEASES_OUTPUT_PATH)

.PHONY: docs-clean
docs-clean: docs-sources-clean ## Remove artefacts generated by the documentation build
	rm -rf $(DOCS_PUBLIC)

##@ Deployment

ifndef ignore-not-found
  ignore-not-found = false
endif

.PHONY: install
install: manifests kustomize sync-deployment-crds ## Install CRDs into the K8s cluster specified in ~/.kube/config.
	$(KUSTOMIZE) build config/crds | $(KUBECTL) apply -f -
	
.PHONY: uninstall
uninstall: manifests kustomize ## Uninstall CRDs from the K8s cluster specified in ~/.kube/config. Call with ignore-not-found=true to ignore resource not found errors during deletion.
	$(KUSTOMIZE) build config/crds | $(KUBECTL) delete --ignore-not-found=$(ignore-not-found) -f -

.PHONY: sync-deployment-crds
sync-deployment-crds:
	mkdir -p chart/crds
	cp config/crds/bases/*.yaml chart/crds/

##@ Dependencies

## Location to install dependencies to
LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

## Location of the Go module that pins the tool versions
TOOLS_DIR ?= $(shell pwd)/tools

## Tool Binaries
KUBECTL ?= kubectl
KUSTOMIZE ?= $(LOCALBIN)/kustomize
CONTROLLER_GEN ?= $(LOCALBIN)/controller-gen
ENVTEST ?= $(LOCALBIN)/setup-envtest
GOLANGCI_LINT = $(LOCALBIN)/golangci-lint
KIND ?= $(LOCALBIN)/kind
HUGO ?= $(LOCALBIN)/hugo
DOC2GO ?= $(LOCALBIN)/doc2go
HTMLTEST ?= $(LOCALBIN)/htmltest
GOTESTSUM ?= $(LOCALBIN)/gotestsum
GOCOVER_COBERTURA ?= $(LOCALBIN)/gocover-cobertura
SEMANTIC_RELEASE ?= $(LOCALBIN)/semantic-release

## Tool Versions, read from $(TOOLS_DIR)/go.mod (updated by Dependabot)
KUSTOMIZE_VERSION ?= $(call toolver,sigs.k8s.io/kustomize/kustomize/v5)
CONTROLLER_TOOLS_VERSION ?= $(call toolver,sigs.k8s.io/controller-tools/cmd/controller-gen)
ENVTEST_VERSION ?= $(call toolver,sigs.k8s.io/controller-runtime/tools/setup-envtest)
GOLANGCI_LINT_VERSION ?= $(call toolver,github.com/golangci/golangci-lint/v2/cmd/golangci-lint)
KIND_VERSION ?= $(call toolver,sigs.k8s.io/kind)
HUGO_VERSION ?= $(call toolver,github.com/gohugoio/hugo)
HTMLTEST_VERSION ?= $(call toolver,github.com/wjdp/htmltest)
DOC2GO_VERSION ?= $(call toolver,go.abhg.dev/doc2go)
GOTESTSUM_VERSION ?= $(call toolver,gotest.tools/gotestsum)
GOCOVER_COBERTURA_VERSION ?= $(call toolver,github.com/t-yuki/gocover-cobertura)
SEMANTIC_RELEASE_VERSION ?= $(call toolver,github.com/go-semantic-release/semantic-release/v2/cmd/semantic-release)
# Plugins are downloaded at runtime, so pin them as well; the npm files-updater is unused
SEMANTIC_RELEASE_PLUGINS ?= --provider github@1.19.0 --ci-condition github@1.11.0 \
	--commit-analyzer default@1.15.0 --changelog-generator default@1.15.0 --files-updater=

.PHONY: kustomize
kustomize: $(KUSTOMIZE) ## Download kustomize locally if necessary.
$(KUSTOMIZE): $(LOCALBIN)
	$(call go-install-tool,$(KUSTOMIZE),sigs.k8s.io/kustomize/kustomize/v5,$(KUSTOMIZE_VERSION))

.PHONY: controller-gen
controller-gen: $(CONTROLLER_GEN) ## Download controller-gen locally if necessary.
$(CONTROLLER_GEN): $(LOCALBIN)
	$(call go-install-tool,$(CONTROLLER_GEN),sigs.k8s.io/controller-tools/cmd/controller-gen,$(CONTROLLER_TOOLS_VERSION))

.PHONY: envtest
envtest: $(ENVTEST) ## Download setup-envtest locally if necessary.
$(ENVTEST): $(LOCALBIN)
	$(call go-install-tool,$(ENVTEST),sigs.k8s.io/controller-runtime/tools/setup-envtest,$(ENVTEST_VERSION))

.PHONY: golangci-lint
golangci-lint: $(GOLANGCI_LINT) ## Download golangci-lint locally if necessary.
$(GOLANGCI_LINT): $(LOCALBIN)
	$(call go-install-tool,$(GOLANGCI_LINT),github.com/golangci/golangci-lint/v2/cmd/golangci-lint,$(GOLANGCI_LINT_VERSION))

.PHONY: kind
kind: $(KIND) ## Download kind locally if necessary.
$(KIND): $(LOCALBIN)
	$(call go-install-tool,$(KIND),sigs.k8s.io/kind,$(KIND_VERSION))

.PHONY: hugo
hugo: $(HUGO) ## Download hugo locally if necessary.
$(HUGO): $(LOCALBIN)
	$(call go-install-tool,$(HUGO),github.com/gohugoio/hugo,$(HUGO_VERSION))

.PHONY: htmltest
htmltest: $(HTMLTEST) ## Download muffet locally if necessary.
$(HTMLTEST): $(LOCALBIN)
	$(call go-install-tool,$(HTMLTEST),github.com/wjdp/htmltest,$(HTMLTEST_VERSION))

.PHONY: doc2go
doc2go: $(DOC2GO) ## Download doc2go locally if necessary.
$(DOC2GO): $(LOCALBIN)
	$(call go-install-tool,$(DOC2GO),go.abhg.dev/doc2go,$(DOC2GO_VERSION))

.PHONY: gotestsum
gotestsum: $(GOTESTSUM) ## Download gotestsum locally if necessary.
$(GOTESTSUM): $(LOCALBIN)
	$(call go-install-tool,$(GOTESTSUM),gotest.tools/gotestsum,$(GOTESTSUM_VERSION))

.PHONY: gocover-cobertura
gocover-cobertura: $(GOCOVER_COBERTURA) ## Download gocover-cobertura locally if necessary.
$(GOCOVER_COBERTURA): $(LOCALBIN)
	$(call go-install-tool,$(GOCOVER_COBERTURA),github.com/t-yuki/gocover-cobertura,$(GOCOVER_COBERTURA_VERSION))

.PHONY: semantic-release
semantic-release: $(SEMANTIC_RELEASE) ## Download go-semantic-release locally if necessary.
$(SEMANTIC_RELEASE): $(LOCALBIN)
	$(call go-install-tool,$(SEMANTIC_RELEASE),github.com/go-semantic-release/semantic-release/v2/cmd/semantic-release,$(SEMANTIC_RELEASE_VERSION))


# go-install-tool will 'go install' any package with custom target and name of binary, if it doesn't exist
# $1 - target path with name of binary
# $2 - package REPOSITORY_URL which can be installed
# $3 - specific version of package
# The version is expanded only once, since toolver runs go list.
define go-install-tool
@version="$(3)" ;\
[ -f "$(1)-$${version}" ] && [ "$$(readlink -- "$(1)" 2>/dev/null)" = "$(1)-$${version}" ] || { \
set -e; \
package=$(2)@$${version} ;\
echo "Downloading $${package}" ;\
rm -f "$(1)" ;\
GOBIN="$(LOCALBIN)" go install $${package} ;\
mv "$(LOCALBIN)/$$(basename "$(1)")" "$(1)-$${version}" ;\
} ;\
ln -sf "$$(realpath "$(1)-$${version}")" "$(1)"
endef

define gomodver
$(shell go list -m -f '{{if .Replace}}{{.Replace.Version}}{{else}}{{.Version}}{{end}}' $(1) 2>/dev/null)
endef

# toolver prints the version of the module of tool package $1 pinned in $(TOOLS_DIR)/go.mod.
# go install pkg@version still builds each tool with its own dependency versions.
define toolver
$(or $(shell GOWORK=off go -C $(TOOLS_DIR) list -f '{{.Module.Version}}' $(1)),$(error Cannot read version of $(1) from $(TOOLS_DIR)/go.mod))
endef
