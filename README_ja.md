# Azure SDK for Go のサンプル

[English](README.md)

[Azure SDK for Go](https://github.com/Azure/azure-sdk-for-go) の使い方を、ローカルのエミュレーターで試せる統合テスト集です。Azure サブスクリプションを用意せずに、各サンプルを実行・デバッグできます。

| サンプル | エミュレーター |
| --- | --- |
| [Blob Storage](test/blob/blob_test.go) | Azurite |
| [Queue Storage](test/queue/queue_test.go) | Azurite |
| [Table Storage](test/table/table_test.go) | Azurite |
| [Cosmos DB](test/cosmos/cosmos_test.go) | Azure Cosmos DB エミュレーター |
| [Service Bus](test/servicebus/servicebus_test.go) | Azure Service Bus エミュレーター |
| [App Configuration: ラベルで環境別の設定を取得](test/appconfig/appconfig_test.go) | Azure App Configuration エミュレーター |
| [Event Hubs: Blob に保存した位置から受信を再開](test/eventhubs/eventhubs_test.go) | Azure Event Hubs エミュレーターと Azurite |
| [Azure Data Explorer: KQL で HTTP エラーをサービス別に集計](test/kusto/kusto_test.go) | Kusto エミュレーター（任意） |

## サンプルの実行

Go 1.27.4 以降と Docker Compose が使える Docker 環境が必要です。GNU Make がある場合は、リポジトリのルートで次のコマンドを実行します。

```bash
make up
docker compose logs -f servicebus-emulator
```

`Emulator Service is Successfully Up!` が表示されたら、Ctrl+C でログの表示を終了します。エミュレーターは起動したままなので、次のコマンドでテストを実行したり、IDE からデバッグしたりできます。

```bash
make test            # Kusto 以外の全サンプル
make test-eventhubs  # Event Hubs のみ
make help            # ターゲットとサンプル名の一覧
```

終了時は `make down` でエミュレーターを停止します。名前付きボリュームは残ります。ローカルのエミュレーターデータも削除したい場合だけ、`docker compose --profile kusto down -v` を使います。

**Make を使わない場合：** `docker compose up -d` で起動し、同じログメッセージを確認してから `go test -v -count=1 ./...` を実行します。Event Hubs のみを試すには `./...` を `./test/eventhubs` に置き換えます。停止には `docker compose --profile kusto down` を使います。

### Kusto サンプルを試す場合

[Kusto エミュレーター](https://learn.microsoft.com/azure/data-explorer/kusto-emulator-install) には SSE4.2・AVX2 対応の x86-64 CPU が必要です（ARM は非対応、メモリは 4 GB 推奨）。通常の Compose 起動とテストからは除外しています。`make test-kusto` で起動し、`curl` で応答を待ってからテストを実行できます。Make を使わない場合は次のとおりです。

```bash
docker compose up -d kusto
curl -fsS --retry 20 --retry-all-errors --retry-delay 2 -H 'Content-Type: application/json' \
  -d '{"csl":".show cluster"}' http://localhost:8080/v1/rest/mgmt
go test -v -count=1 -tags=kusto ./test/kusto
docker compose --profile kusto down
```
