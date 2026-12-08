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

var brandsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Creates a brand from a name and settings, including primary and secondary\ncolors. Brands supply the logo, colors, and styling that templates render with.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "name",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "settings",
			Required: true,
			BodyPath: "settings",
		},
		&requestflag.Flag[*string]{
			Name:     "id",
			BodyPath: "id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "snippets",
			BodyPath: "snippets",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
		&requestflag.Flag[string]{
			Name:       "x-idempotency-expiration",
			HeaderPath: "x-idempotency-expiration",
		},
	},
	Action:          handleBrandsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"settings": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "settings.colors",
			InnerField: "colors",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "settings.email",
			InnerField: "email",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "settings.inapp",
			InnerField: "inapp",
		},
	},
	"snippets": {
		&requestflag.InnerFlag[any]{
			Name:       "snippets.items",
			InnerField: "items",
		},
	},
})

var brandsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Returns one brand by id, including its colors, logo and styling settings,\nHandlebars snippets, and published version.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brand_id",
		},
	},
	Action:          handleBrandsRetrieve,
	HideHelpCommand: true,
}

var brandsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Replaces a brand with the values you supply, so send the complete settings and\nsnippets rather than only the fields you want changed.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brand_id",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "The name of the brand.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "settings",
			BodyPath: "settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "snippets",
			BodyPath: "snippets",
		},
	},
	Action:          handleBrandsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"settings": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "settings.colors",
			InnerField: "colors",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "settings.email",
			InnerField: "email",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "settings.inapp",
			InnerField: "inapp",
		},
	},
	"snippets": {
		&requestflag.InnerFlag[any]{
			Name:       "snippets.items",
			InnerField: "items",
		},
	},
})

var brandsList = cli.Command{
	Name:    "list",
	Usage:   "Lists the workspace's brands. Every entry carries its name, styling settings,\nsnippets, and published version.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[*string]{
			Name:      "cursor",
			Usage:     "A unique identifier that allows for fetching the next set of brands.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "The number of brands to return per page. Defaults to 100, which is also the maximum.",
			Default:   100,
			QueryPath: "limit",
		},
	},
	Action:          handleBrandsList,
	HideHelpCommand: true,
}

var brandsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Deletes a brand by id. Reassign any template or tenant that references it before\ndeleting to keep their styling intact.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "brand-id",
			Required:  true,
			PathParam: "brand_id",
		},
	},
	Action:          handleBrandsDelete,
	HideHelpCommand: true,
}

func handleBrandsCreate(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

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

	params := courier.BrandNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Brands.New(ctx, params, options...)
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
		Title:          "brands create",
		Transform:      transform,
	})
}

func handleBrandsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Brands.Get(ctx, cmd.Value("brand-id").(string), options...)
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
		Title:          "brands retrieve",
		Transform:      transform,
	})
}

func handleBrandsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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

	params := courier.BrandUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Brands.Update(
		ctx,
		cmd.Value("brand-id").(string),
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
		Title:          "brands update",
		Transform:      transform,
	})
}

func handleBrandsList(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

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

	params := courier.BrandListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Brands.List(ctx, params, options...)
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
		Title:          "brands list",
		Transform:      transform,
	})
}

func handleBrandsDelete(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("brand-id") && len(unusedArgs) > 0 {
		cmd.Set("brand-id", unusedArgs[0])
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

	return client.Brands.Delete(ctx, cmd.Value("brand-id").(string), options...)
}
