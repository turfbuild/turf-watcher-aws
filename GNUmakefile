# The next unreleased version, so a local build never carries a published
# version number. RELEASING.md bumps it after each release.
VERSION       ?= 0.1.0-dev
# renovate: datasource=go depName=github.com/golangci/golangci-lint/v2
GOLANGCI_LINT ?= go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
# renovate: datasource=go depName=github.com/yannh/kubeconform
KUBECONFORM   ?= go run github.com/yannh/kubeconform/cmd/kubeconform@v0.8.0
TOFU          ?= tofu
IMAGE         ?= turf-watcher-aws:dev
CHART         := charts/turf-watcher-aws
CRD_SCHEMAS   := https://raw.githubusercontent.com/datreeio/CRDs-catalog/main/{{.Group}}/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json

default: build

.PHONY: build
build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/ ./cmd/turf-watcher-aws

# No test calls AWS: CloudTrail and STS are fakes, and most clocks are simulated.
.PHONY: test
test:
	go test ./... -count=1 -race

.PHONY: bench
bench:
	go test ./watcher/match/ -run '^$$' -bench . -benchmem

# The chart on a throwaway kind cluster, between the in-memory turf.Signals
# endpoint and a fake AWS. Needs docker, kind, kubectl, helm and jq. KEEP=1
# keeps the cluster.
.PHONY: teste2e
teste2e:
	./hack/e2e.sh

# The watcher's image, for the local platform.
.PHONY: image
image:
	docker build --build-context library=../turf-watcher-go -t $(IMAGE) --build-arg VERSION=$(VERSION) .

# The chart: lint, render each ci/ values file through kubeconform, and check
# what the schema refuses and that no RBAC is rendered.
.PHONY: chart
chart:
	set -e; for values in $(CHART)/ci/*.yaml; do \
	  helm lint $(CHART) -f $$values; \
	  helm template turf-watcher $(CHART) --namespace turf-system -f $$values \
	    | $(KUBECONFORM) -strict -summary -schema-location default -schema-location '$(CRD_SCHEMAS)' -; \
	done
	./hack/chart-refusals.sh $(CHART)

# The Terraform example, checked and never applied.
.PHONY: example
example:
	$(TOFU) -chdir=examples/iam-role fmt -check -diff
	$(TOFU) -chdir=examples/iam-role init -backend=false -input=false
	$(TOFU) -chdir=examples/iam-role validate
	$(TOFU) -chdir=examples/iam-role test

.PHONY: fmt
fmt:
	gofmt -w .

.PHONY: lint
lint:
	go vet ./...
	test -z "$$(gofmt -l .)"
	$(GOLANGCI_LINT) run ./...
