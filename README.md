# Azure SDK for Go samples

[日本語](README_ja.md)

These integration tests show how to use the [Azure SDK for Go](https://github.com/Azure/azure-sdk-for-go) with local emulators. You can run and debug the samples without an Azure subscription.

| Sample | Emulator |
| --- | --- |
| [Blob Storage](test/blob/blob_test.go) | Azurite |
| [Queue Storage](test/queue/queue_test.go) | Azurite |
| [Table Storage](test/table/table_test.go) | Azurite |
| [Cosmos DB](test/cosmos/cosmos_test.go) | Azure Cosmos DB emulator |
| [Service Bus](test/servicebus/servicebus_test.go) | Azure Service Bus emulator |
| [App Configuration: environment-specific settings](test/appconfig/appconfig_test.go) | Azure App Configuration emulator |
| [Event Hubs: resume reading from a Blob checkpoint](test/eventhubs/eventhubs_test.go) | Azure Event Hubs emulator and Azurite |
| [Azure Data Explorer: count HTTP errors by service with KQL](test/kusto/kusto_test.go) | Kusto emulator (optional) |

## Run the samples

You need Go 1.27.4 or later and Docker with Docker Compose. With GNU Make installed, start the default emulators from the repository root:

```bash
make up
docker compose logs -f servicebus-emulator
```

When `Emulator Service is Successfully Up!` appears, press Ctrl+C to leave the log. The emulators stay running, so you can run tests or debug them in your IDE:

```bash
make test            # All samples except Kusto
make test-eventhubs  # Event Hubs only
make help            # List all targets and sample names
```

When finished, run `make down` to stop the emulators and keep their named volumes. Use `docker compose --profile kusto down -v` only if you also want to delete the local emulator data.

**Without Make:** Start with `docker compose up -d`, wait for the same log message, then run `go test -v -count=1 ./...` (or `./test/eventhubs` instead of `./...` for Event Hubs only). Stop with `docker compose --profile kusto down`.

### Optional Kusto sample

The [Kusto emulator](https://learn.microsoft.com/azure/data-explorer/kusto-emulator-install) requires an x86-64 CPU with SSE4.2 and AVX2 (ARM is not supported); 4 GB RAM is recommended. It is excluded from the default Compose stack and test run. `make test-kusto` starts it, waits for readiness using `curl`, and runs the tagged test. Without Make:

```bash
docker compose up -d kusto
curl -fsS --retry 20 --retry-all-errors --retry-delay 2 -H 'Content-Type: application/json' \
  -d '{"csl":".show cluster"}' http://localhost:8080/v1/rest/mgmt
go test -v -count=1 -tags=kusto ./test/kusto
docker compose --profile kusto down
```
