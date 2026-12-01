package mocktest

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMockCommandArgs_UsesDummyAPIKey(t *testing.T) {
	args := mockCommandArgs("./cmd/mercury", "accounts", "list")

	require.Equal(t, []string{
		"run", "./cmd/mercury",
		"--base-url", mockServerURL.String(),
		"--api-key", "test-api-key",
		"accounts", "list",
	}, args)
}
