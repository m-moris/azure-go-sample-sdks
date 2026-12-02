package appconfig

import (
	"context"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/data/azappconfig"
	"github.com/stretchr/testify/require"
)

func TestLabeledSettings(t *testing.T) {
	const connection = "Endpoint=http://127.0.0.1:8483;Id=sample;Secret=bG9jYWwtZW11bGF0b3I="
	client, err := azappconfig.NewClientFromConnectionString(connection, nil)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	const key = "sample:log-level"
	settings := map[string]string{"dev": "debug", "prod": "warn"}
	for label, value := range settings {
		_, err := client.SetSetting(ctx, key, &value, &azappconfig.SetSettingOptions{Label: &label})
		require.NoError(t, err)
		defer func() {
			_, err := client.DeleteSetting(ctx, key, &azappconfig.DeleteSettingOptions{Label: &label})
			require.NoError(t, err)
		}()
	}
	for label, value := range settings {
		response, err := client.GetSetting(ctx, key, &azappconfig.GetSettingOptions{Label: &label})
		require.NoError(t, err)
		require.Equal(t, &value, response.Value)
	}
}
