// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/tidwall/gjson"
	"github.com/trycourier/courier-cli/v6/internal/apiquery"
	"github.com/trycourier/courier-cli/v6/internal/requestflag"
	"github.com/trycourier/courier-go/v4"
	"github.com/trycourier/courier-go/v4/option"
	"github.com/urfave/cli/v3"
)

var tenantsTemplatesRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Returns a tenant's notification template with its content, version, and created,\nupdated, and published timestamps.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tenant-id",
			Required:  true,
			PathParam: "tenant_id",
		},
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "template_id",
		},
	},
	Action:          handleTenantsTemplatesRetrieve,
	HideHelpCommand: true,
}

var tenantsTemplatesList = cli.Command{
	Name:    "list",
	Usage:   "Lists a tenant's notification templates, each carrying its version and published\ntimestamp. Paged.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tenant-id",
			Required:  true,
			PathParam: "tenant_id",
		},
		&requestflag.Flag[*string]{
			Name:      "cursor",
			Usage:     "Continue the pagination with the next cursor",
			QueryPath: "cursor",
		},
		&requestflag.Flag[*int64]{
			Name:      "limit",
			Usage:     "The number of templates to return (defaults to 20, maximum value of 100)",
			QueryPath: "limit",
		},
	},
	Action:          handleTenantsTemplatesList,
	HideHelpCommand: true,
}

var tenantsTemplatesDelete = cli.Command{
	Name:    "delete",
	Usage:   "Deletes a tenant's notification template by id. Sends for that tenant then use\nthe workspace template registered under the same id.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tenant-id",
			Required:  true,
			PathParam: "tenant_id",
		},
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "template_id",
		},
	},
	Action:          handleTenantsTemplatesDelete,
	HideHelpCommand: true,
}

var tenantsTemplatesPublish = cli.Command{
	Name:    "publish",
	Usage:   "Publishes a version of a tenant's notification template, making it the content\nthat tenant's sends render from until you publish another.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tenant-id",
			Required:  true,
			PathParam: "tenant_id",
		},
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "template_id",
		},
		&requestflag.Flag[string]{
			Name:     "version",
			Usage:    `The version of the template to publish: "latest", or a version string, which is "v" followed by an ISO 8601 timestamp (e.g., "v2026-11-20T15:04:05.123Z"). If not provided, defaults to "latest".`,
			Default:  "latest",
			BodyPath: "version",
		},
	},
	Action:          handleTenantsTemplatesPublish,
	HideHelpCommand: true,
}

var tenantsTemplatesReplace = requestflag.WithInnerFlags(cli.Command{
	Name:    "replace",
	Usage:   "Creates or updates a notification template scoped to one tenant, letting a\ntenant override the content the workspace template would send.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tenant-id",
			Required:  true,
			PathParam: "tenant_id",
		},
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "template_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "template",
			Usage:    "Template configuration for creating or updating a tenant notification template",
			Required: true,
			BodyPath: "template",
		},
		&requestflag.Flag[bool]{
			Name:     "published",
			Usage:    "Whether to publish the template immediately after saving. When true, the template becomes the active/published version. When false (default), the template is saved as a draft.",
			Default:  false,
			BodyPath: "published",
		},
	},
	Action:          handleTenantsTemplatesReplace,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"template": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "template.content",
			InnerField: "content",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "template.channels",
			InnerField: "channels",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "template.providers",
			InnerField: "providers",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "template.routing",
			InnerField: "routing",
		},
	},
})

func handleTenantsTemplatesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("template-id") && len(unusedArgs) > 0 {
		cmd.Set("template-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := courier.TenantTemplateGetParams{
		TenantID: cmd.Value("tenant-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Tenants.Templates.Get(
		ctx,
		cmd.Value("template-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "tenants:templates retrieve",
		Transform:      transform,
	})
}

func handleTenantsTemplatesList(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("tenant-id") && len(unusedArgs) > 0 {
		cmd.Set("tenant-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := courier.TenantTemplateListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Tenants.Templates.List(
		ctx,
		cmd.Value("tenant-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "tenants:templates list",
		Transform:      transform,
	})
}

func handleTenantsTemplatesDelete(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("template-id") && len(unusedArgs) > 0 {
		cmd.Set("template-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := courier.TenantTemplateDeleteParams{
		TenantID: cmd.Value("tenant-id").(string),
	}

	return client.Tenants.Templates.Delete(
		ctx,
		cmd.Value("template-id").(string),
		params,
		options...,
	)
}

func handleTenantsTemplatesPublish(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("template-id") && len(unusedArgs) > 0 {
		cmd.Set("template-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := courier.TenantTemplatePublishParams{
		TenantID: cmd.Value("tenant-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Tenants.Templates.Publish(
		ctx,
		cmd.Value("template-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "tenants:templates publish",
		Transform:      transform,
	})
}

func handleTenantsTemplatesReplace(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("template-id") && len(unusedArgs) > 0 {
		cmd.Set("template-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := courier.TenantTemplateReplaceParams{
		TenantID: cmd.Value("tenant-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Tenants.Templates.Replace(
		ctx,
		cmd.Value("template-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "tenants:templates replace",
		Transform:      transform,
	})
}
