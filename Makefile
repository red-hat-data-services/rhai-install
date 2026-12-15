.PHONY: lint test fmt

lint:
	$(MAKE) -C cmd/rhai lint

test:
	$(MAKE) -C cmd/rhai test

fmt:
	$(MAKE) -C cmd/rhai fmt
