.PHONY: helm-feature-releases helm-feature-releases-once template/feature-combined

helm-feature-releases:
	$(MAKE) -C examples/helm-feature-releases run

helm-feature-releases-once:
	$(MAKE) -C examples/helm-feature-releases run-once

run/%:
	$(MAKE) -C examples/helm-feature-releases "$@"

template/feature-combined:
	$(MAKE) -C examples/helm-feature-releases "$@"
