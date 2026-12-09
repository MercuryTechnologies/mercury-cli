package cmd

import (
	"context"
	"testing"

	"github.com/MercuryTechnologies/mercury-cli/internal/requestflag"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestReadsPipedData(t *testing.T) {
	t.Parallel()

	run := func(t *testing.T, bodyType BodyContentType, args ...string) bool {
		t.Helper()
		var reads bool
		cmd := &cli.Command{
			Name: "download",
			Flags: []cli.Flag{
				&requestflag.Flag[string]{Name: "statement-id", PathParam: "statementId"},
				&requestflag.Flag[string]{Name: "output"},
			},
			Action: func(_ context.Context, cmd *cli.Command) error {
				reads = readsPipedData(cmd, bodyType)
				return nil
			},
		}
		require.NoError(t, cmd.Run(context.Background(), append([]string{"download"}, args...)))
		return reads
	}

	t.Run("no body with every path parameter set leaves stdin alone", func(t *testing.T) {
		t.Parallel()
		require.False(t, run(t, EmptyBody, "--statement-id", "stmt_1", "--output", "out.pdf"))
	})

	t.Run("no body with a path parameter unset reads stdin", func(t *testing.T) {
		t.Parallel()
		require.True(t, run(t, EmptyBody, "--output", "out.pdf"))
	})

	t.Run("a JSON body reads stdin", func(t *testing.T) {
		t.Parallel()
		require.True(t, run(t, ApplicationJSON, "--statement-id", "stmt_1"))
	})

	t.Run("a binary body never reads stdin as data", func(t *testing.T) {
		t.Parallel()
		require.False(t, run(t, ApplicationOctetStream))
	})
}
