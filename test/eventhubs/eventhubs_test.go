package eventhubs

import (
	"context"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/to"
	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azeventhubs/v2"
	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azeventhubs/v2/checkpoints"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/container"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestResumeFromCheckpoint(t *testing.T) {
	const (
		namespace  = "localhost:5673"
		connection = "Endpoint=sb://" + namespace + ";SharedAccessKeyName=RootManageSharedAccessKey;SharedAccessKey=SAS_KEY_VALUE;UseDevelopmentEmulator=true;"
		storage    = "DefaultEndpointsProtocol=http;AccountName=devstoreaccount1;AccountKey=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==;BlobEndpoint=http://127.0.0.1:40000/devstoreaccount1;"
		hub        = "events"
		group      = azeventhubs.DefaultConsumerGroup
		partition  = "0"
	)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	// チェックポイントが他のテスト実行と混ざらないよう、専用の Blob コンテナを作る。
	run := uuid.NewString()
	blobs, err := container.NewClientFromConnectionString(storage, "checkpoints-"+run, nil)
	require.NoError(t, err)
	_, err = blobs.Create(ctx, nil)
	require.NoError(t, err)
	defer func() {
		_, err := blobs.Delete(ctx, nil)
		require.NoError(t, err)
	}()
	store, err := checkpoints.NewBlobStore(blobs, nil)
	require.NoError(t, err)

	consumer, err := azeventhubs.NewConsumerClientFromConnectionString(connection, hub, group, nil)
	require.NoError(t, err)
	defer consumer.Close(ctx)

	// 既存のイベントを読み直さないよう、送信前にパーティションの末尾を確認する。
	props, err := consumer.GetPartitionProperties(ctx, partition, nil)
	require.NoError(t, err)
	start := azeventhubs.StartPosition{Earliest: to.Ptr(true)}
	if !props.IsEmpty {
		start = azeventhubs.StartPosition{SequenceNumber: &props.LastEnqueuedSequenceNumber}
	}
	producer, err := azeventhubs.NewProducerClientFromConnectionString(connection, hub, nil)
	require.NoError(t, err)
	defer producer.Close(ctx)
	batch, err := producer.NewEventDataBatch(ctx, &azeventhubs.EventDataBatchOptions{PartitionID: to.Ptr(partition)})
	require.NoError(t, err)
	for _, body := range []string{run + "-first", run + "-second"} {
		require.NoError(t, batch.AddEventData(&azeventhubs.EventData{Body: []byte(body)}, nil))
	}
	require.NoError(t, producer.SendEventDataBatch(ctx, batch, nil))

	readOne := func(position azeventhubs.StartPosition) *azeventhubs.ReceivedEventData {
		t.Helper()
		reader, err := consumer.NewPartitionClient(partition, &azeventhubs.PartitionClientOptions{StartPosition: position})
		require.NoError(t, err)
		defer reader.Close(ctx)
		events, err := reader.ReceiveEvents(ctx, 1, nil)
		require.NoError(t, err)
		require.Len(t, events, 1)
		return events[0]
	}
	first := readOne(start)
	require.Equal(t, run+"-first", string(first.Body))

	// 1 件目を処理した位置を Blob に保存する。
	require.NoError(t, store.SetCheckpoint(ctx, azeventhubs.Checkpoint{
		FullyQualifiedNamespace: namespace, EventHubName: hub, ConsumerGroup: group,
		PartitionID: partition, SequenceNumber: &first.SequenceNumber, Offset: &first.Offset,
	}, nil))

	// 保存した位置の次から受信を再開し、2 件目だけが返ることを確認する。
	saved, err := store.ListCheckpoints(ctx, namespace, hub, group, nil)
	require.NoError(t, err)
	require.Len(t, saved, 1)
	require.NotNil(t, saved[0].SequenceNumber)
	second := readOne(azeventhubs.StartPosition{SequenceNumber: saved[0].SequenceNumber})
	require.Equal(t, run+"-second", string(second.Body))
}
