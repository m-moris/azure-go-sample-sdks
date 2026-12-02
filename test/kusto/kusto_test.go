//go:build kusto

package kusto

import (
	"context"
	"testing"
	"time"

	"github.com/Azure/azure-kusto-go/azkustodata"
	"github.com/Azure/azure-kusto-go/azkustodata/kql"
	"github.com/Azure/azure-kusto-go/azkustodata/query"
	"github.com/stretchr/testify/require"
)

func TestServiceErrors(t *testing.T) {
	client, err := azkustodata.New(azkustodata.NewConnectionStringBuilder("http://localhost:8080"))
	require.NoError(t, err)
	defer client.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	result, err := client.Query(ctx, "NetDefaultDB", kql.New(`
		datatable(Service:string, Status:int)
			["api", 200, "api", 500, "api", 503, "web", 200]
		| summarize Requests=count(), Errors=countif(Status >= 500) by Service
		| order by Errors desc`))
	require.NoError(t, err)

	type summary struct {
		Service  string
		Requests int64
		Errors   int64
	}
	rows, err := query.ToStructs[summary](result)
	require.NoError(t, err)
	require.Equal(t, []summary{
		{Service: "api", Requests: 3, Errors: 2},
		{Service: "web", Requests: 1, Errors: 0},
	}, rows)
}
