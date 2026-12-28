// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/trycourier/courier-cli/v6/internal/mocktest"
	"github.com/trycourier/courier-cli/v6/internal/requestflag"
)

func TestProvidersCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"providers", "create",
			"--provider", "sendgrid",
			"--alias", "sendgrid-marketing",
			"--settings", "{api_key: bar}",
			"--title", "title",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"provider: sendgrid\n" +
			"alias: sendgrid-marketing\n" +
			"settings:\n" +
			"  api_key: bar\n" +
			"title: title\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"providers", "create",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})
}

func TestProvidersRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"providers", "retrieve",
			"--id", "id",
		)
	})
}

func TestProvidersUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"providers", "update",
			"--id", "id",
			"--provider", "sendgrid",
			"--alias", "sendgrid-marketing",
			"--settings", "{api_key: bar}",
			"--title", "title",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"provider: sendgrid\n" +
			"alias: sendgrid-marketing\n" +
			"settings:\n" +
			"  api_key: bar\n" +
			"title: title\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"providers", "update",
			"--id", "id",
		)
	})
}

func TestProvidersList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"providers", "list",
			"--cursor", "cursor",
		)
	})
}

func TestProvidersDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"providers", "delete",
			"--id", "id",
		)
	})
}

func TestProvidersPatch(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"providers", "patch",
			"--id", "id",
			"--patch", "{op: replace, path: /alias, from: from, value: sendgrid-marketing}",
			"--patch", "{op: replace, path: /settings/api_key, from: from, value: SG.xxxxxxxx}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(providersPatch)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"providers", "patch",
			"--id", "id",
			"--patch.op", "replace",
			"--patch.path", "/alias",
			"--patch.from", "from",
			"--patch.value", "sendgrid-marketing",
			"--patch.op", "replace",
			"--patch.path", "/settings/api_key",
			"--patch.from", "from",
			"--patch.value", "SG.xxxxxxxx",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"patch:\n" +
			"  - op: replace\n" +
			"    path: /alias\n" +
			"    from: from\n" +
			"    value: sendgrid-marketing\n" +
			"  - op: replace\n" +
			"    path: /settings/api_key\n" +
			"    from: from\n" +
			"    value: SG.xxxxxxxx\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"providers", "patch",
			"--id", "id",
		)
	})
}
