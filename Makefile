SAMPLES := appconfig blob cosmos eventhubs queue servicebus table

.PHONY: help up down test test-kusto $(addprefix test-,$(SAMPLES))

help:
	@echo 'make up          Start the default emulators'
	@echo 'make test        Run all tests except Kusto (after make up)'
	@echo 'make test-NAME   Run one sample: $(SAMPLES) (after make up)'
	@echo 'make test-kusto  Start Kusto, wait for readiness, and run its test'
	@echo 'make down        Stop all emulators; keep named volumes'

up:
	docker compose up -d

down:
	docker compose --profile kusto down

test:
	go test -v -count=1 ./...

$(addprefix test-,$(SAMPLES)): test-%:
	go test -v -count=1 ./test/$*

test-kusto:
	docker compose up -d kusto
	curl -fsS --retry 20 --retry-all-errors --retry-delay 2 --max-time 5 \
		-H 'Content-Type: application/json' -d '{"csl":".show cluster"}' \
		http://localhost:8080/v1/rest/mgmt > /dev/null
	go test -v -count=1 -tags=kusto ./test/kusto
