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
