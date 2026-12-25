.PHONY: lint test fmt build install snapshot

lint test fmt build install snapshot:
	$(MAKE) -C cmd/rhai $@

KIND_CHARTS := charts/cert-manager-operator charts/gateway-api-crds charts/sail-operator \
               charts/inference-gateway charts/kserve-llmisvc
CHART_DIR ?= dist/charts

.PHONY: chart/lint chart/template chart/package chart/smoke
chart/lint:
	helm lint --strict --namespace kserve $(KIND_CHARTS) charts/kserve-runtimes

# Render chart defaults. The packaged Kind profile is checked by the Helm SDK.
chart/template:
	helm template charts/cert-manager-operator --include-crds >/dev/null
	helm template charts/gateway-api-crds --include-crds >/dev/null
	helm template charts/sail-operator --include-crds >/dev/null
	helm template charts/inference-gateway >/dev/null
	helm template charts/kserve-llmisvc -n kserve --include-crds >/dev/null
	helm template charts/kserve-runtimes >/dev/null

chart/package: chart/lint chart/template
	helm package --destination "$(CHART_DIR)" $(KIND_CHARTS)

chart/smoke:
	CHART_DIR="$(CHART_DIR)" go test -short=false -count=1 -timeout=40m -v ./tests/e2e/charts
