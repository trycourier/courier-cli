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

var providersCreate = cli.Command{
	Name:    "create",
	Usage:   "Configures a provider integration from a Courier provider key and its settings.\nCheck the catalog endpoint for the schema each provider expects.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "provider",
			Usage:    `The provider key identifying the type (e.g. "sendgrid", "twilio"). Must be a known Courier provider — see the catalog endpoint for valid keys.`,
			Required: true,
			BodyPath: "provider",
		},
		&requestflag.Flag[string]{
			Name:     "alias",
			Usage:    "Optional alias for this configuration.",
			BodyPath: "alias",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "settings",
			Usage:    "Provider-specific settings (snake_case keys). Defaults to an empty object when omitted. Use the catalog endpoint to discover required fields for a given provider — omitting a required field returns a 400 validation error. Set `rate_limit` to cap this configuration's send rate: `{ \"rate\": <number greater than 0>, \"period\": \"second\" | \"minute\" | \"hour\" }`, e.g. `{ \"rate\": 0.5, \"period\": \"minute\" }` for one send every 2 minutes. The interval between sends (`period` divided by `rate`) must be from 1 millisecond to 12 hours, otherwise the request returns a 400 `InvalidRateLimit` error. The limit applies per configuration and per environment (a test-environment configuration has its own limit). Sends above the rate are queued, not dropped, and changes take up to 60 seconds to apply. It has no effect on observability or CDP integrations, which do not send messages. Omit it or set it to null for no limit.",
			BodyPath: "settings",
		},
		&requestflag.Flag[string]{
			Name:     "title",
			Usage:    `Optional display title. Omit to use "Default Configuration".`,
			BodyPath: "title",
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
	Action:          handleProvidersCreate,
	HideHelpCommand: true,
}

var providersRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Returns one configured provider by id, including its channel, provider key,\nalias, title, and current settings.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleProvidersRetrieve,
	HideHelpCommand: true,
}

var providersUpdate = cli.Command{
	Name:    "update",
	Usage:   "Replaces a provider's configuration in full, clearing any field you omit rather\nthan merging it. Send the complete settings object.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "provider",
			Usage:    "The provider key identifying the type. Required on every request because it selects the provider-specific settings schema for validation.",
			Required: true,
			BodyPath: "provider",
		},
		&requestflag.Flag[string]{
			Name:     "alias",
			Usage:    "Updated alias. Omit to clear.",
			BodyPath: "alias",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "settings",
			Usage:    "Provider-specific settings (snake_case keys). Replaces the full settings object — omitted settings fields are removed. Use the catalog endpoint to check required fields. Set `rate_limit` to cap this configuration's send rate: `{ \"rate\": <number greater than 0>, \"period\": \"second\" | \"minute\" | \"hour\" }`, e.g. `{ \"rate\": 0.5, \"period\": \"minute\" }` for one send every 2 minutes. The interval between sends (`period` divided by `rate`) must be from 1 millisecond to 12 hours, otherwise the request returns a 400 `InvalidRateLimit` error. The limit applies per configuration and per environment (a test-environment configuration has its own limit). Sends above the rate are queued, not dropped, and changes take up to 60 seconds to apply. It has no effect on observability or CDP integrations, which do not send messages. Omitting `rate_limit` or setting it to null removes any existing limit, including one set in Studio.",
			BodyPath: "settings",
		},
		&requestflag.Flag[string]{
			Name:     "title",
			Usage:    "Updated display title.",
			BodyPath: "title",
		},
	},
	Action:          handleProvidersUpdate,
	HideHelpCommand: true,
}

var providersList = cli.Command{
	Name:    "list",
	Usage:   "Lists the provider integrations configured in the workspace, one entry per\nchannel and provider key with its alias and settings.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Opaque cursor for fetching the next page.",
			QueryPath: "cursor",
		},
	},
	Action:          handleProvidersList,
	HideHelpCommand: true,
}

var providersDelete = cli.Command{
	Name:    "delete",
	Usage:   "Deletes a provider configuration. A template that uses the provider directly\nblocks the delete with a 409. Routing strategies that name the provider block it\nonly in a production environment. In any other environment the delete goes ahead\nand updates those strategies: the provider is removed from each one, and a\nstrategy left with no providers is unlinked from every template that uses it and\nthen archived. To keep a strategy, change it before deleting the provider.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleProvidersDelete,
	HideHelpCommand: true,
}

var providersPatch = requestflag.WithInnerFlags(cli.Command{
	Name:    "patch",
	Usage:   "Applies JSON Patch (RFC 6902) operations to a provider configuration and keeps\nevery field the operations don't touch. Paths address the provider as it is\nreturned: /title, /alias and /settings/<key>. The operations apply in order, and\nif one fails, nothing is saved.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "patch",
			Usage:    "Operations to apply, in order. Paths address the provider as it is returned: `/title`, `/alias`, `/provider`, and `/settings/<key>` with the snake_case setting keys, including nested paths such as `/settings/rate_limit/rate`. If any operation fails, for example a `test`, nothing is saved and the request returns a 400. The result can't change `provider`, remove `title`, or add other top-level fields. Removing `/alias` clears it.",
			Required: true,
			BodyPath: "patch",
		},
	},
	Action:          handleProvidersPatch,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"patch": {
		&requestflag.InnerFlag[string]{
			Name:       "patch.op",
			Usage:      "The operation to perform.",
			InnerField: "op",
		},
		&requestflag.InnerFlag[string]{
			Name:       "patch.path",
			Usage:      "JSON Pointer to the field to operate on, such as `/settings/api_key`.",
			InnerField: "path",
		},
		&requestflag.InnerFlag[string]{
			Name:       "patch.from",
			Usage:      "JSON Pointer to the source field for `move` and `copy`.",
			InnerField: "from",
		},
		&requestflag.InnerFlag[any]{
			Name:       "patch.value",
			Usage:      "The value for `add`, `replace` and `test`. Any JSON value.",
			InnerField: "value",
		},
	},
})

func handleProvidersCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.ProviderNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Providers.New(ctx, params, options...)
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
		Title:          "providers create",
		Transform:      transform,
	})
}

func handleProvidersRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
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
	_, err = client.Providers.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "providers retrieve",
		Transform:      transform,
	})
}

func handleProvidersUpdate(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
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

	params := courier.ProviderUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Providers.Update(
		ctx,
		cmd.Value("id").(string),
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
		Title:          "providers update",
		Transform:      transform,
	})
}

func handleProvidersList(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.ProviderListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Providers.List(ctx, params, options...)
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
		Title:          "providers list",
		Transform:      transform,
	})
}

func handleProvidersDelete(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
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

	return client.Providers.Delete(ctx, cmd.Value("id").(string), options...)
}

func handleProvidersPatch(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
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

	params := courier.ProviderPatchParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Providers.Patch(
		ctx,
		cmd.Value("id").(string),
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
		Title:          "providers patch",
		Transform:      transform,
	})
}
