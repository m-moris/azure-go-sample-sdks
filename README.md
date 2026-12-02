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

Use Go 1.27.4 or later and Docker with Docker Compose. From the repository root, start the emulators and follow the Service Bus startup log:

```bash
docker compose up -d
docker compose logs -f servicebus-emulator
```

Once you see `Emulator Service is Successfully Up!`, press Ctrl+C to stop following the log. The emulators keep running. Run all tests, or select a single package:

```bash
go test -v -count=1 ./...
# Blob Storage only
go test -v -count=1 ./test/blob
```

You can also debug individual tests in your IDE while the emulators are running. When finished, run `docker compose down`. To delete the local emulator data volumes as well, use `docker compose down -v` instead.

### Optional Kusto sample

The [Kusto emulator](https://learn.microsoft.com/azure/data-explorer/kusto-emulator-install) requires an x86-64 CPU with SSE4.2 and AVX2 (ARM is not supported); 4 GB RAM is recommended. It is excluded from the default Compose stack and test run. Start it, wait for the query endpoint to respond, and run the tagged test:

```bash
docker compose up -d kusto
curl -fsS --retry 20 --retry-all-errors --retry-delay 2 -H 'Content-Type: application/json' \
  -d '{"csl":".show cluster"}' http://localhost:8080/v1/rest/mgmt
go test -v -count=1 -tags=kusto ./test/kusto
docker compose --profile kusto down
```
