// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/trycourier/courier-cli/v6/internal/mocktest"
	"github.com/trycourier/courier-cli/v6/internal/requestflag"
)

func TestBulkAddUsers(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"bulk", "add-users",
			"--job-id", "job_id",
			"--user", "{data: {name: Jane}, preferences: {categories: {foo: {status: OPTED_IN, channel_preferences: [{channel: direct_message}], rules: [{until: until, start: start}]}}, notifications: {foo: {status: OPTED_IN, channel_preferences: [{channel: direct_message}], rules: [{until: until, start: start}]}}}, profile: {email: bar}, recipient: user_abc, to: {account_id: account_id, context: {tenant_id: tenant_id}, data: {foo: bar}, email: email, list_id: list_id, locale: locale, phone_number: phone_number, preferences: {notifications: {foo: {status: OPTED_IN, channel_preferences: [{channel: direct_message}], rules: [{until: until, start: start}], source: subscription}}, categories: {foo: {status: OPTED_IN, channel_preferences: [{channel: direct_message}], rules: [{until: until, start: start}], source: subscription}}, templateId: templateId}, tenant_id: tenant_id, user_id: user_id}}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(bulkAddUsers)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"bulk", "add-users",
			"--job-id", "job_id",
			"--user.data", "{name: Jane}",
			"--user.preferences", "{categories: {foo: {status: OPTED_IN, channel_preferences: [{channel: direct_message}], rules: [{until: until, start: start}]}}, notifications: {foo: {status: OPTED_IN, channel_preferences: [{channel: direct_message}], rules: [{until: until, start: start}]}}}",
			"--user.profile", "{email: bar}",
			"--user.recipient", "user_abc",
			"--user.to", "{account_id: account_id, context: {tenant_id: tenant_id}, data: {foo: bar}, email: email, list_id: list_id, locale: locale, phone_number: phone_number, preferences: {notifications: {foo: {status: OPTED_IN, channel_preferences: [{channel: direct_message}], rules: [{until: until, start: start}], source: subscription}}, categories: {foo: {status: OPTED_IN, channel_preferences: [{channel: direct_message}], rules: [{until: until, start: start}], source: subscription}}, templateId: templateId}, tenant_id: tenant_id, user_id: user_id}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"users:\n" +
			"  - data:\n" +
			"      name: Jane\n" +
			"    preferences:\n" +
			"      categories:\n" +
			"        foo:\n" +
			"          status: OPTED_IN\n" +
			"          channel_preferences:\n" +
			"            - channel: direct_message\n" +
			"          rules:\n" +
			"            - until: until\n" +
			"              start: start\n" +
			"      notifications:\n" +
			"        foo:\n" +
			"          status: OPTED_IN\n" +
			"          channel_preferences:\n" +
			"            - channel: direct_message\n" +
			"          rules:\n" +
			"            - until: until\n" +
			"              start: start\n" +
			"    profile:\n" +
			"      email: bar\n" +
			"    recipient: user_abc\n" +
			"    to:\n" +
			"      account_id: account_id\n" +
			"      context:\n" +
			"        tenant_id: tenant_id\n" +
			"      data:\n" +
			"        foo: bar\n" +
			"      email: email\n" +
			"      list_id: list_id\n" +
			"      locale: locale\n" +
			"      phone_number: phone_number\n" +
			"      preferences:\n" +
			"        notifications:\n" +
			"          foo:\n" +
			"            status: OPTED_IN\n" +
			"            channel_preferences:\n" +
			"              - channel: direct_message\n" +
			"            rules:\n" +
			"              - until: until\n" +
			"                start: start\n" +
			"            source: subscription\n" +
			"        categories:\n" +
			"          foo:\n" +
			"            status: OPTED_IN\n" +
			"            channel_preferences:\n" +
			"              - channel: direct_message\n" +
			"            rules:\n" +
			"              - until: until\n" +
			"                start: start\n" +
			"            source: subscription\n" +
			"        templateId: templateId\n" +
			"      tenant_id: tenant_id\n" +
			"      user_id: user_id\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"bulk", "add-users",
			"--job-id", "job_id",
		)
	})
}

func TestBulkCreateJob(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"bulk", "create-job",
			"--message", "{event: welcome-series, brand: bnd_01kx4mrd0pfzw8wt7pn7p2fzag, content: {body: body, title: title}, data: {campaign: bar}, locale: {foo: {foo: bar}}, message: {brand_id: brand_id, channels: {foo: {brand_id: brand_id, if: if, metadata: {utm: {campaign: campaign, content: content, medium: medium, source: source, term: term}}, override: {foo: bar}, providers: [string], routing_method: all, timeouts: {channel: 0, provider: 0}}}, content: {body: body, title: title}, data: {foo: bar}, metadata: {event: event, tags: [string], trace_id: trace_id, utm: {campaign: campaign, content: content, medium: medium, source: source, term: term}}, providers: {foo: {if: if, metadata: {utm: {campaign: campaign, content: content, medium: medium, source: source, term: term}}, override: {foo: bar}, timeouts: 0}}, routing: {channels: [string], method: all}, template: template}, override: {foo: bar}, template: template}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(bulkCreateJob)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"bulk", "create-job",
			"--message.event", "welcome-series",
			"--message.brand", "bnd_01kx4mrd0pfzw8wt7pn7p2fzag",
			"--message.content", "{body: body, title: title}",
			"--message.data", "{campaign: bar}",
			"--message.locale", "{foo: {foo: bar}}",
			"--message.message", "{brand_id: brand_id, channels: {foo: {brand_id: brand_id, if: if, metadata: {utm: {campaign: campaign, content: content, medium: medium, source: source, term: term}}, override: {foo: bar}, providers: [string], routing_method: all, timeouts: {channel: 0, provider: 0}}}, content: {body: body, title: title}, data: {foo: bar}, metadata: {event: event, tags: [string], trace_id: trace_id, utm: {campaign: campaign, content: content, medium: medium, source: source, term: term}}, providers: {foo: {if: if, metadata: {utm: {campaign: campaign, content: content, medium: medium, source: source, term: term}}, override: {foo: bar}, timeouts: 0}}, routing: {channels: [string], method: all}, template: template}",
			"--message.override", "{foo: bar}",
			"--message.template", "template",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"message:\n" +
			"  event: welcome-series\n" +
			"  brand: bnd_01kx4mrd0pfzw8wt7pn7p2fzag\n" +
			"  content:\n" +
			"    body: body\n" +
			"    title: title\n" +
			"  data:\n" +
			"    campaign: bar\n" +
			"  locale:\n" +
			"    foo:\n" +
			"      foo: bar\n" +
			"  message:\n" +
			"    brand_id: brand_id\n" +
			"    channels:\n" +
			"      foo:\n" +
			"        brand_id: brand_id\n" +
			"        if: if\n" +
			"        metadata:\n" +
			"          utm:\n" +
			"            campaign: campaign\n" +
			"            content: content\n" +
			"            medium: medium\n" +
			"            source: source\n" +
			"            term: term\n" +
			"        override:\n" +
			"          foo: bar\n" +
			"        providers:\n" +
			"          - string\n" +
			"        routing_method: all\n" +
			"        timeouts:\n" +
			"          channel: 0\n" +
			"          provider: 0\n" +
			"    content:\n" +
			"      body: body\n" +
			"      title: title\n" +
			"    data:\n" +
			"      foo: bar\n" +
			"    metadata:\n" +
			"      event: event\n" +
			"      tags:\n" +
			"        - string\n" +
			"      trace_id: trace_id\n" +
			"      utm:\n" +
			"        campaign: campaign\n" +
			"        content: content\n" +
			"        medium: medium\n" +
			"        source: source\n" +
			"        term: term\n" +
			"    providers:\n" +
			"      foo:\n" +
			"        if: if\n" +
			"        metadata:\n" +
			"          utm:\n" +
			"            campaign: campaign\n" +
			"            content: content\n" +
			"            medium: medium\n" +
			"            source: source\n" +
			"            term: term\n" +
			"        override:\n" +
			"          foo: bar\n" +
			"        timeouts: 0\n" +
			"    routing:\n" +
			"      channels:\n" +
			"        - string\n" +
			"      method: all\n" +
			"    template: template\n" +
			"  override:\n" +
			"    foo: bar\n" +
			"  template: template\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"bulk", "create-job",
		)
	})
}

func TestBulkListUsers(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"bulk", "list-users",
			"--job-id", "job_id",
			"--cursor", "cursor",
		)
	})
}

func TestBulkRetrieveJob(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"bulk", "retrieve-job",
			"--job-id", "job_id",
		)
	})
}

func TestBulkRunJob(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"bulk", "run-job",
			"--job-id", "job_id",
		)
	})
}
