LAB_DIR ?= $(CURDIR)/.lab
LAB_PATH := $(abspath $(LAB_DIR))
EXPERIMENTS := single feature feature-same-base feature-combined feature-scoped-base \
               feature-cross-namespace feature-standalone-base base-repeat-upgrade
EXPERIMENT_TARGETS := $(addprefix run/,$(EXPERIMENTS))

# Each run publishes the fixture version tags to the shared local registry.
.NOTPARALLEL:
.PHONY: help up cluster registry publish run status down run-once template/feature-combined $(EXPERIMENT_TARGETS)

help:
	@printf '%s\n' \
	  'up        Start or reuse Kind and the OCI registry' \
	  'cluster   Start or reuse just Kind' \
	  'registry  Start or reuse just the OCI registry' \
	  'publish   Publish the chart fixtures to OCI without starting Kind' \
	  'run       Run every experiment using the reusable lab' \
	  'template/feature-combined  Render the combined chart as YAML without Kind' \
	  'status    Show the lab kubeconfig, context, and registry address' \
	  'down      Remove the lab cluster and registry' \
	  'run-once  Run in a separate disposable lab and clean up on exit'
	@printf '\nIndividual experiments\n'
	@printf '  %s\n' $(EXPERIMENT_TARGETS)

up: cluster registry

cluster:
	@bash scripts/cluster.sh up "$(LAB_PATH)"

registry:
	@bash scripts/registry.sh up "$(LAB_PATH)"

publish: registry
	@bash scripts/publish.sh --lab "$(LAB_PATH)"

run: up
	@bash scripts/run.sh --lab "$(LAB_PATH)"

$(EXPERIMENT_TARGETS): up
	@bash scripts/run.sh --lab "$(LAB_PATH)" "$(@:run/%=%)"

template/feature-combined:
	@bash scripts/template.sh "$(LAB_PATH)"

status:
	@bash scripts/cluster.sh status "$(LAB_PATH)"
	@bash scripts/registry.sh status "$(LAB_PATH)"

down:
	@bash scripts/cluster.sh down "$(LAB_PATH)"
	@bash scripts/registry.sh down "$(LAB_PATH)"
	@rmdir "$(LAB_PATH)" 2>/dev/null || true

run-once:
	+@bash scripts/run-once.sh "$(MAKE)"
