// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/trycourier/courier-cli/v6/internal/mocktest"
	"github.com/trycourier/courier-cli/v6/internal/requestflag"
)

func TestBrandsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"brands", "create",
			"--name", "My Brand",
			"--settings", "{colors: {primary: '#9D3789', secondary: '#FFFFFF'}, email: {footer: {inheritDefault: true, markdown: markdown, social: {facebook: {url: url}, instagram: {url: url}, linkedin: {url: url}, medium: {url: url}, twitter: {url: url}}}, head: {inheritDefault: true, content: content}, header: {logo: {href: href, image: image}, barColor: barColor, inheritDefault: true}, templateOverride: {enabled: true, backgroundColor: backgroundColor, blocksBackgroundColor: blocksBackgroundColor, footer: footer, head: head, header: header, width: width, mjml: {enabled: true, backgroundColor: backgroundColor, blocksBackgroundColor: blocksBackgroundColor, footer: footer, head: head, header: header, width: width}, footerBackgroundColor: footerBackgroundColor, footerFullWidth: true}}, inapp: {colors: {primary: primary, secondary: secondary}, icons: {bell: bell, message: message}, widgetBackground: {bottomColor: bottomColor, topColor: topColor}, borderRadius: borderRadius, disableMessageIcon: true, fontFamily: fontFamily, placement: top}}",
			"--id", "id",
			"--snippets", "{items: [{name: name, value: value}]}",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(brandsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"brands", "create",
			"--name", "My Brand",
			"--settings.colors", "{primary: '#9D3789', secondary: '#FFFFFF'}",
			"--settings.email", "{footer: {inheritDefault: true, markdown: markdown, social: {facebook: {url: url}, instagram: {url: url}, linkedin: {url: url}, medium: {url: url}, twitter: {url: url}}}, head: {inheritDefault: true, content: content}, header: {logo: {href: href, image: image}, barColor: barColor, inheritDefault: true}, templateOverride: {enabled: true, backgroundColor: backgroundColor, blocksBackgroundColor: blocksBackgroundColor, footer: footer, head: head, header: header, width: width, mjml: {enabled: true, backgroundColor: backgroundColor, blocksBackgroundColor: blocksBackgroundColor, footer: footer, head: head, header: header, width: width}, footerBackgroundColor: footerBackgroundColor, footerFullWidth: true}}",
			"--settings.inapp", "{colors: {primary: primary, secondary: secondary}, icons: {bell: bell, message: message}, widgetBackground: {bottomColor: bottomColor, topColor: topColor}, borderRadius: borderRadius, disableMessageIcon: true, fontFamily: fontFamily, placement: top}",
			"--id", "id",
			"--snippets.items", "[{name: name, value: value}]",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: My Brand\n" +
			"settings:\n" +
			"  colors:\n" +
			"    primary: '#9D3789'\n" +
			"    secondary: '#FFFFFF'\n" +
			"  email:\n" +
			"    footer:\n" +
			"      inheritDefault: true\n" +
			"      markdown: markdown\n" +
			"      social:\n" +
			"        facebook:\n" +
			"          url: url\n" +
			"        instagram:\n" +
			"          url: url\n" +
			"        linkedin:\n" +
			"          url: url\n" +
			"        medium:\n" +
			"          url: url\n" +
			"        twitter:\n" +
			"          url: url\n" +
			"    head:\n" +
			"      inheritDefault: true\n" +
			"      content: content\n" +
			"    header:\n" +
			"      logo:\n" +
			"        href: href\n" +
			"        image: image\n" +
			"      barColor: barColor\n" +
			"      inheritDefault: true\n" +
			"    templateOverride:\n" +
			"      enabled: true\n" +
			"      backgroundColor: backgroundColor\n" +
			"      blocksBackgroundColor: blocksBackgroundColor\n" +
			"      footer: footer\n" +
			"      head: head\n" +
			"      header: header\n" +
			"      width: width\n" +
			"      mjml:\n" +
			"        enabled: true\n" +
			"        backgroundColor: backgroundColor\n" +
			"        blocksBackgroundColor: blocksBackgroundColor\n" +
			"        footer: footer\n" +
			"        head: head\n" +
			"        header: header\n" +
			"        width: width\n" +
			"      footerBackgroundColor: footerBackgroundColor\n" +
			"      footerFullWidth: true\n" +
			"  inapp:\n" +
			"    colors:\n" +
			"      primary: primary\n" +
			"      secondary: secondary\n" +
			"    icons:\n" +
			"      bell: bell\n" +
			"      message: message\n" +
			"    widgetBackground:\n" +
			"      bottomColor: bottomColor\n" +
			"      topColor: topColor\n" +
			"    borderRadius: borderRadius\n" +
			"    disableMessageIcon: true\n" +
			"    fontFamily: fontFamily\n" +
			"    placement: top\n" +
			"id: id\n" +
			"snippets:\n" +
			"  items:\n" +
			"    - name: name\n" +
			"      value: value\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"brands", "create",
			"--idempotency-key", "order-ORD-456-user-123",
			"--x-idempotency-expiration", "604800",
		)
	})
}

func TestBrandsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"brands", "retrieve",
			"--brand-id", "brand_id",
		)
	})
}

func TestBrandsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"brands", "update",
			"--brand-id", "brand_id",
			"--name", "My Brand",
			"--settings", "{colors: {primary: '#9D3789', secondary: '#FFFFFF'}, email: {footer: {inheritDefault: true, markdown: markdown, social: {facebook: {url: url}, instagram: {url: url}, linkedin: {url: url}, medium: {url: url}, twitter: {url: url}}}, head: {inheritDefault: true, content: content}, header: {logo: {href: href, image: image}, barColor: barColor, inheritDefault: true}, templateOverride: {enabled: true, backgroundColor: backgroundColor, blocksBackgroundColor: blocksBackgroundColor, footer: footer, head: head, header: header, width: width, mjml: {enabled: true, backgroundColor: backgroundColor, blocksBackgroundColor: blocksBackgroundColor, footer: footer, head: head, header: header, width: width}, footerBackgroundColor: footerBackgroundColor, footerFullWidth: true}}, inapp: {colors: {primary: primary, secondary: secondary}, icons: {bell: bell, message: message}, widgetBackground: {bottomColor: bottomColor, topColor: topColor}, borderRadius: borderRadius, disableMessageIcon: true, fontFamily: fontFamily, placement: top}}",
			"--snippets", "{items: [{name: name, value: value}]}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(brandsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"brands", "update",
			"--brand-id", "brand_id",
			"--name", "My Brand",
			"--settings.colors", "{primary: '#9D3789', secondary: '#FFFFFF'}",
			"--settings.email", "{footer: {inheritDefault: true, markdown: markdown, social: {facebook: {url: url}, instagram: {url: url}, linkedin: {url: url}, medium: {url: url}, twitter: {url: url}}}, head: {inheritDefault: true, content: content}, header: {logo: {href: href, image: image}, barColor: barColor, inheritDefault: true}, templateOverride: {enabled: true, backgroundColor: backgroundColor, blocksBackgroundColor: blocksBackgroundColor, footer: footer, head: head, header: header, width: width, mjml: {enabled: true, backgroundColor: backgroundColor, blocksBackgroundColor: blocksBackgroundColor, footer: footer, head: head, header: header, width: width}, footerBackgroundColor: footerBackgroundColor, footerFullWidth: true}}",
			"--settings.inapp", "{colors: {primary: primary, secondary: secondary}, icons: {bell: bell, message: message}, widgetBackground: {bottomColor: bottomColor, topColor: topColor}, borderRadius: borderRadius, disableMessageIcon: true, fontFamily: fontFamily, placement: top}",
			"--snippets.items", "[{name: name, value: value}]",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"name: My Brand\n" +
			"settings:\n" +
			"  colors:\n" +
			"    primary: '#9D3789'\n" +
			"    secondary: '#FFFFFF'\n" +
			"  email:\n" +
			"    footer:\n" +
			"      inheritDefault: true\n" +
			"      markdown: markdown\n" +
			"      social:\n" +
			"        facebook:\n" +
			"          url: url\n" +
			"        instagram:\n" +
			"          url: url\n" +
			"        linkedin:\n" +
			"          url: url\n" +
			"        medium:\n" +
			"          url: url\n" +
			"        twitter:\n" +
			"          url: url\n" +
			"    head:\n" +
			"      inheritDefault: true\n" +
			"      content: content\n" +
			"    header:\n" +
			"      logo:\n" +
			"        href: href\n" +
			"        image: image\n" +
			"      barColor: barColor\n" +
			"      inheritDefault: true\n" +
			"    templateOverride:\n" +
			"      enabled: true\n" +
			"      backgroundColor: backgroundColor\n" +
			"      blocksBackgroundColor: blocksBackgroundColor\n" +
			"      footer: footer\n" +
			"      head: head\n" +
			"      header: header\n" +
			"      width: width\n" +
			"      mjml:\n" +
			"        enabled: true\n" +
			"        backgroundColor: backgroundColor\n" +
			"        blocksBackgroundColor: blocksBackgroundColor\n" +
			"        footer: footer\n" +
			"        head: head\n" +
			"        header: header\n" +
			"        width: width\n" +
			"      footerBackgroundColor: footerBackgroundColor\n" +
			"      footerFullWidth: true\n" +
			"  inapp:\n" +
			"    colors:\n" +
			"      primary: primary\n" +
			"      secondary: secondary\n" +
			"    icons:\n" +
			"      bell: bell\n" +
			"      message: message\n" +
			"    widgetBackground:\n" +
			"      bottomColor: bottomColor\n" +
			"      topColor: topColor\n" +
			"    borderRadius: borderRadius\n" +
			"    disableMessageIcon: true\n" +
			"    fontFamily: fontFamily\n" +
			"    placement: top\n" +
			"snippets:\n" +
			"  items:\n" +
			"    - name: name\n" +
			"      value: value\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"brands", "update",
			"--brand-id", "brand_id",
		)
	})
}

func TestBrandsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"brands", "list",
			"--cursor", "cursor",
			"--limit", "1",
		)
	})
}

func TestBrandsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"brands", "delete",
			"--brand-id", "brand_id",
		)
	})
}
