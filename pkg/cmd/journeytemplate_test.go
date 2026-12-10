// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/trycourier/courier-cli/v6/internal/mocktest"
	"github.com/trycourier/courier-cli/v6/internal/requestflag"
)

func TestJourneysTemplatesCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "create",
			"--template-id", "x",
			"--channel", "email",
			"--notification", "{brand: {id: id}, content: {elements: [{channels: [string], if: if, loop: loop, ref: ref, channel: email, elements: [{channels: [string], if: if, loop: loop, ref: ref, align: left, background_color: background_color, border_color: border_color, border_size: border_size, content: Welcome!, elements: [{type: string, alt_text: alt_text, background_color: background_color, bold: true, color: color, content: content, disable_tracking: true, font_size: font_size, highlight: highlight, href: href, italic: true, src: src, strikethrough: true, underline: true, width: width}], font_size: font_size, format: markdown, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, text_style: text, type: text}], font_family: font_family, font_size: font_size, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, raw: {foo: bar}, type: channel}], version: '2022-01-01'}, name: Welcome email, subscription: {topic_id: topic_id}, tags: [string]}",
			"--provider-key", "x",
			"--state", "state",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(journeysTemplatesCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "create",
			"--template-id", "x",
			"--channel", "email",
			"--notification.brand", "{id: id}",
			"--notification.content", "{elements: [{channels: [string], if: if, loop: loop, ref: ref, channel: email, elements: [{channels: [string], if: if, loop: loop, ref: ref, align: left, background_color: background_color, border_color: border_color, border_size: border_size, content: Welcome!, elements: [{type: string, alt_text: alt_text, background_color: background_color, bold: true, color: color, content: content, disable_tracking: true, font_size: font_size, highlight: highlight, href: href, italic: true, src: src, strikethrough: true, underline: true, width: width}], font_size: font_size, format: markdown, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, text_style: text, type: text}], font_family: font_family, font_size: font_size, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, raw: {foo: bar}, type: channel}], version: '2022-01-01'}",
			"--notification.name", "Welcome email",
			"--notification.subscription", "{topic_id: topic_id}",
			"--notification.tags", "[string]",
			"--provider-key", "x",
			"--state", "state",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"channel: email\n" +
			"notification:\n" +
			"  brand:\n" +
			"    id: id\n" +
			"  content:\n" +
			"    elements:\n" +
			"      - channels:\n" +
			"          - string\n" +
			"        if: if\n" +
			"        loop: loop\n" +
			"        ref: ref\n" +
			"        channel: email\n" +
			"        elements:\n" +
			"          - channels:\n" +
			"              - string\n" +
			"            if: if\n" +
			"            loop: loop\n" +
			"            ref: ref\n" +
			"            align: left\n" +
			"            background_color: background_color\n" +
			"            border_color: border_color\n" +
			"            border_size: border_size\n" +
			"            content: Welcome!\n" +
			"            elements:\n" +
			"              - type: string\n" +
			"                alt_text: alt_text\n" +
			"                background_color: background_color\n" +
			"                bold: true\n" +
			"                color: color\n" +
			"                content: content\n" +
			"                disable_tracking: true\n" +
			"                font_size: font_size\n" +
			"                highlight: highlight\n" +
			"                href: href\n" +
			"                italic: true\n" +
			"                src: src\n" +
			"                strikethrough: true\n" +
			"                underline: true\n" +
			"                width: width\n" +
			"            font_size: font_size\n" +
			"            format: markdown\n" +
			"            line_height: line_height\n" +
			"            locales:\n" +
			"              foo:\n" +
			"                content: content\n" +
			"                elements:\n" +
			"                  - foo: bar\n" +
			"                href: href\n" +
			"                raw:\n" +
			"                  foo: bar\n" +
			"                src: src\n" +
			"                title: title\n" +
			"            padding: padding\n" +
			"            text_style: text\n" +
			"            type: text\n" +
			"        font_family: font_family\n" +
			"        font_size: font_size\n" +
			"        line_height: line_height\n" +
			"        locales:\n" +
			"          foo:\n" +
			"            content: content\n" +
			"            elements:\n" +
			"              - foo: bar\n" +
			"            href: href\n" +
			"            raw:\n" +
			"              foo: bar\n" +
			"            src: src\n" +
			"            title: title\n" +
			"        padding: padding\n" +
			"        raw:\n" +
			"          foo: bar\n" +
			"        type: channel\n" +
			"    version: '2022-01-01'\n" +
			"  name: Welcome email\n" +
			"  subscription:\n" +
			"    topic_id: topic_id\n" +
			"  tags:\n" +
			"    - string\n" +
			"providerKey: x\n" +
			"state: state\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"journeys:templates", "create",
			"--template-id", "x",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})
}

func TestJourneysTemplatesRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "retrieve",
			"--template-id", "x",
			"--notification-id", "x",
			"--version", "version",
		)
	})
}

func TestJourneysTemplatesList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "list",
			"--template-id", "x",
			"--cursor", "cursor",
			"--limit", "1",
		)
	})
}

func TestJourneysTemplatesArchive(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "archive",
			"--template-id", "x",
			"--notification-id", "x",
		)
	})
}

func TestJourneysTemplatesListVersions(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "list-versions",
			"--template-id", "x",
			"--notification-id", "x",
		)
	})
}

func TestJourneysTemplatesPublish(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "publish",
			"--template-id", "x",
			"--notification-id", "x",
			"--version", "v321669910225",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("version: v321669910225")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"journeys:templates", "publish",
			"--template-id", "x",
			"--notification-id", "x",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})
}

func TestJourneysTemplatesPutContent(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "put-content",
			"--template-id", "x",
			"--notification-id", "x",
			"--content", "{elements: [{channels: [string], if: if, loop: loop, ref: ref, channel: email, elements: [{channels: [string], loop: loop, ref: ref, title: Welcome!, type: meta}, {channels: [string], if: if, loop: loop, ref: ref, align: left, background_color: background_color, border_color: border_color, border_size: border_size, content: 'Hello {{data.name}}.', elements: [{type: string, alt_text: alt_text, background_color: background_color, bold: true, color: color, content: content, disable_tracking: true, font_size: font_size, highlight: highlight, href: href, italic: true, src: src, strikethrough: true, underline: true, width: width}], font_size: font_size, format: markdown, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, text_style: text, type: text}], font_family: font_family, font_size: font_size, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, raw: {foo: bar}, type: channel}], version: '2022-01-01'}",
			"--state", "DRAFT",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(journeysTemplatesPutContent)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "put-content",
			"--template-id", "x",
			"--notification-id", "x",
			"--content.elements", "[{channels: [string], if: if, loop: loop, ref: ref, channel: email, elements: [{channels: [string], loop: loop, ref: ref, title: Welcome!, type: meta}, {channels: [string], if: if, loop: loop, ref: ref, align: left, background_color: background_color, border_color: border_color, border_size: border_size, content: 'Hello {{data.name}}.', elements: [{type: string, alt_text: alt_text, background_color: background_color, bold: true, color: color, content: content, disable_tracking: true, font_size: font_size, highlight: highlight, href: href, italic: true, src: src, strikethrough: true, underline: true, width: width}], font_size: font_size, format: markdown, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, text_style: text, type: text}], font_family: font_family, font_size: font_size, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, raw: {foo: bar}, type: channel}]",
			"--content.version", "2022-01-01",
			"--state", "DRAFT",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"content:\n" +
			"  elements:\n" +
			"    - channels:\n" +
			"        - string\n" +
			"      if: if\n" +
			"      loop: loop\n" +
			"      ref: ref\n" +
			"      channel: email\n" +
			"      elements:\n" +
			"        - channels:\n" +
			"            - string\n" +
			"          loop: loop\n" +
			"          ref: ref\n" +
			"          title: Welcome!\n" +
			"          type: meta\n" +
			"        - channels:\n" +
			"            - string\n" +
			"          if: if\n" +
			"          loop: loop\n" +
			"          ref: ref\n" +
			"          align: left\n" +
			"          background_color: background_color\n" +
			"          border_color: border_color\n" +
			"          border_size: border_size\n" +
			"          content: Hello {{data.name}}.\n" +
			"          elements:\n" +
			"            - type: string\n" +
			"              alt_text: alt_text\n" +
			"              background_color: background_color\n" +
			"              bold: true\n" +
			"              color: color\n" +
			"              content: content\n" +
			"              disable_tracking: true\n" +
			"              font_size: font_size\n" +
			"              highlight: highlight\n" +
			"              href: href\n" +
			"              italic: true\n" +
			"              src: src\n" +
			"              strikethrough: true\n" +
			"              underline: true\n" +
			"              width: width\n" +
			"          font_size: font_size\n" +
			"          format: markdown\n" +
			"          line_height: line_height\n" +
			"          locales:\n" +
			"            foo:\n" +
			"              content: content\n" +
			"              elements:\n" +
			"                - foo: bar\n" +
			"              href: href\n" +
			"              raw:\n" +
			"                foo: bar\n" +
			"              src: src\n" +
			"              title: title\n" +
			"          padding: padding\n" +
			"          text_style: text\n" +
			"          type: text\n" +
			"      font_family: font_family\n" +
			"      font_size: font_size\n" +
			"      line_height: line_height\n" +
			"      locales:\n" +
			"        foo:\n" +
			"          content: content\n" +
			"          elements:\n" +
			"            - foo: bar\n" +
			"          href: href\n" +
			"          raw:\n" +
			"            foo: bar\n" +
			"          src: src\n" +
			"          title: title\n" +
			"      padding: padding\n" +
			"      raw:\n" +
			"        foo: bar\n" +
			"      type: channel\n" +
			"  version: '2022-01-01'\n" +
			"state: DRAFT\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"journeys:templates", "put-content",
			"--template-id", "x",
			"--notification-id", "x",
		)
	})
}

func TestJourneysTemplatesPutLocale(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "put-locale",
			"--template-id", "x",
			"--notification-id", "x",
			"--locale-id", "x",
			"--element", "{id: elem_1, content: 'Hola {{data.name}}.', elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}",
			"--element", "{id: elem_2, content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: Bienvenido!}",
			"--state", "DRAFT",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(journeysTemplatesPutLocale)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "put-locale",
			"--template-id", "x",
			"--notification-id", "x",
			"--locale-id", "x",
			"--element.id", "elem_1",
			"--element.content", "Hola {{data.name}}.",
			"--element.elements", "[{foo: bar}]",
			"--element.href", "href",
			"--element.raw", "{foo: bar}",
			"--element.src", "src",
			"--element.title", "title",
			"--element.id", "elem_2",
			"--element.content", "content",
			"--element.elements", "[{foo: bar}]",
			"--element.href", "href",
			"--element.raw", "{foo: bar}",
			"--element.src", "src",
			"--element.title", "Bienvenido!",
			"--state", "DRAFT",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"elements:\n" +
			"  - id: elem_1\n" +
			"    content: Hola {{data.name}}.\n" +
			"    elements:\n" +
			"      - foo: bar\n" +
			"    href: href\n" +
			"    raw:\n" +
			"      foo: bar\n" +
			"    src: src\n" +
			"    title: title\n" +
			"  - id: elem_2\n" +
			"    content: content\n" +
			"    elements:\n" +
			"      - foo: bar\n" +
			"    href: href\n" +
			"    raw:\n" +
			"      foo: bar\n" +
			"    src: src\n" +
			"    title: Bienvenido!\n" +
			"state: DRAFT\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"journeys:templates", "put-locale",
			"--template-id", "x",
			"--notification-id", "x",
			"--locale-id", "x",
		)
	})
}

func TestJourneysTemplatesReplace(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "replace",
			"--template-id", "x",
			"--notification-id", "x",
			"--notification", "{brand: {id: id}, content: {elements: [{channels: [string], if: if, loop: loop, ref: ref, align: left, background_color: background_color, border_color: border_color, border_size: border_size, content: content, elements: [{type: string, alt_text: alt_text, background_color: background_color, bold: true, color: color, content: content, disable_tracking: true, font_size: font_size, highlight: highlight, href: href, italic: true, src: src, strikethrough: true, underline: true, width: width}], font_size: font_size, format: markdown, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, text_style: text, type: text}], version: '2022-01-01'}, name: name, subscription: {topic_id: topic_id}, tags: [string]}",
			"--state", "state",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(journeysTemplatesReplace)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "replace",
			"--template-id", "x",
			"--notification-id", "x",
			"--notification.brand", "{id: id}",
			"--notification.content", "{elements: [{channels: [string], if: if, loop: loop, ref: ref, align: left, background_color: background_color, border_color: border_color, border_size: border_size, content: content, elements: [{type: string, alt_text: alt_text, background_color: background_color, bold: true, color: color, content: content, disable_tracking: true, font_size: font_size, highlight: highlight, href: href, italic: true, src: src, strikethrough: true, underline: true, width: width}], font_size: font_size, format: markdown, line_height: line_height, locales: {foo: {content: content, elements: [{foo: bar}], href: href, raw: {foo: bar}, src: src, title: title}}, padding: padding, text_style: text, type: text}], version: '2022-01-01'}",
			"--notification.name", "name",
			"--notification.subscription", "{topic_id: topic_id}",
			"--notification.tags", "[string]",
			"--state", "state",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"notification:\n" +
			"  brand:\n" +
			"    id: id\n" +
			"  content:\n" +
			"    elements:\n" +
			"      - channels:\n" +
			"          - string\n" +
			"        if: if\n" +
			"        loop: loop\n" +
			"        ref: ref\n" +
			"        align: left\n" +
			"        background_color: background_color\n" +
			"        border_color: border_color\n" +
			"        border_size: border_size\n" +
			"        content: content\n" +
			"        elements:\n" +
			"          - type: string\n" +
			"            alt_text: alt_text\n" +
			"            background_color: background_color\n" +
			"            bold: true\n" +
			"            color: color\n" +
			"            content: content\n" +
			"            disable_tracking: true\n" +
			"            font_size: font_size\n" +
			"            highlight: highlight\n" +
			"            href: href\n" +
			"            italic: true\n" +
			"            src: src\n" +
			"            strikethrough: true\n" +
			"            underline: true\n" +
			"            width: width\n" +
			"        font_size: font_size\n" +
			"        format: markdown\n" +
			"        line_height: line_height\n" +
			"        locales:\n" +
			"          foo:\n" +
			"            content: content\n" +
			"            elements:\n" +
			"              - foo: bar\n" +
			"            href: href\n" +
			"            raw:\n" +
			"              foo: bar\n" +
			"            src: src\n" +
			"            title: title\n" +
			"        padding: padding\n" +
			"        text_style: text\n" +
			"        type: text\n" +
			"    version: '2022-01-01'\n" +
			"  name: name\n" +
			"  subscription:\n" +
			"    topic_id: topic_id\n" +
			"  tags:\n" +
			"    - string\n" +
			"state: state\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"journeys:templates", "replace",
			"--template-id", "x",
			"--notification-id", "x",
		)
	})
}

func TestJourneysTemplatesRetrieveContent(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"journeys:templates", "retrieve-content",
			"--template-id", "x",
			"--notification-id", "x",
			"--version", "version",
		)
	})
}
