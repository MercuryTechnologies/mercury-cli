// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/MercuryTechnologies/mercury-cli/internal/mocktest"
)

func TestSpendRequestsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"spend:requests", "create",
			"--memo", "memo",
			"--type", "card",
			"--amount", "0",
			"--card-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--card-kind", "debit",
			"--card-realm", "cardRealm",
			"--duration", "permanent",
			"--expiration-date", "'2016-07-22'",
			"--limit-period", "daily",
			"--nickname", "x",
			"--idempotency-key", "Idempotency-Key",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"memo: memo\n" +
			"type: card\n" +
			"amount: 0\n" +
			"cardId: 182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e\n" +
			"cardKind: debit\n" +
			"cardRealm: cardRealm\n" +
			"duration: permanent\n" +
			"expirationDate: '2016-07-22'\n" +
			"limitPeriod: daily\n" +
			"nickname: x\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"spend:requests", "create",
			"--idempotency-key", "Idempotency-Key",
		)
	})
}

func TestSpendRequestsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"spend:requests", "update",
			"--spend-request-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--memo", "memo",
			"--amount", "0",
			"--clear-expiration-date=true",
			"--duration", "permanent",
			"--expiration-date", "'2016-07-22'",
			"--idempotency-key", "Idempotency-Key",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"memo: memo\n" +
			"amount: 0\n" +
			"clearExpirationDate: true\n" +
			"duration: permanent\n" +
			"expirationDate: '2016-07-22'\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"spend:requests", "update",
			"--spend-request-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--idempotency-key", "Idempotency-Key",
		)
	})
}

func TestSpendRequestsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"spend:requests", "list",
			"--max-items", "10",
			"--card-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--end-before", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--limit", "1",
			"--order", "asc",
			"--requester-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--start-after", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--start-at", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--status", "pending",
			"--type", "card",
		)
	})
}

func TestSpendRequestsCancel(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"spend:requests", "cancel",
			"--spend-request-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--idempotency-key", "Idempotency-Key",
		)
	})
}

func TestSpendRequestsDeny(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"spend:requests", "deny",
			"--spend-request-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
			"--idempotency-key", "Idempotency-Key",
		)
	})
}

func TestSpendRequestsGet(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"spend:requests", "get",
			"--spend-request-id", "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e",
		)
	})
}
