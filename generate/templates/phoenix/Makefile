.PHONY: check check-lanes check-dev check-compile check-test

check:
	+@if [ "$${MIX_ENV+x}" = x ] || [ "$${MIX_BUILD_PATH+x}" = x ]; then \
		$(MAKE) -k -j1 check-lanes; \
	else \
		$(MAKE) -k -j2 check-lanes; \
	fi

check-lanes: check-dev check-test

check-dev:
	@status=0; \
	echo 'check: format'; mix format --check-formatted || { echo 'check: format failed'; status=1; }; \
	if grep -Eq ':credo([^[:alnum:]_]|$$)' mix.exs; then \
		echo 'check: credo'; mix credo --strict || { echo 'check: credo failed'; status=1; }; \
	fi; \
	exit $$status

check-compile:
	@echo 'check: compile'
	MIX_ENV=test mix compile --warnings-as-errors

check-test: check-compile
	@echo 'check: test'
	mix test
