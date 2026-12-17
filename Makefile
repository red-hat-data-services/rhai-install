.PHONY: lint test fmt build install snapshot

lint test fmt build install snapshot:
	$(MAKE) -C cmd/rhai $@
