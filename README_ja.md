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

## サンプルの実行

Go 1.27.4 以降と Docker Compose が使える Docker 環境が必要です。リポジトリのルートでエミュレーターを起動し、Service Bus の起動ログを確認します。

```bash
docker compose up -d
docker compose logs -f servicebus-emulator
```

`Emulator Service is Successfully Up!` が表示されたら、Ctrl+C でログの表示を終了します。エミュレーターは起動したままです。次のように、すべてのテストを実行するか、パッケージを指定して実行します。

```bash
go test -v -count=1 ./...
# Blob Storage のみ
go test -v -count=1 ./test/blob
```

エミュレーターの起動中は、IDE から個別のテストをデバッグできます。終了時は `docker compose down` を実行してください。エミュレーターのデータを保存したボリュームも削除する場合は、代わりに `docker compose down -v` を使います。
