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

var tenantsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Returns one tenant with its name, parent tenant id, default preferences,\nproperties, and the user profile applied to its members.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tenant-id",
			Required:  true,
			PathParam: "tenant_id",
		},
	},
	Action:          handleTenantsRetrieve,
	HideHelpCommand: true,
}

var tenantsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Creates or replaces a tenant from a name, parent, brand, properties, and default\npreferences supplied in the request body.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tenant-id",
			Required:  true,
			PathParam: "tenant_id",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Name of the tenant.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[*string]{
			Name:     "brand-id",
			Usage:    "Brand to be used for the account when one is not specified by the send call.",
			BodyPath: "brand_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "default-preferences",
			BodyPath: "default_preferences",
		},
		&requestflag.Flag[*string]{
			Name:     "parent-tenant-id",
			Usage:    "Tenant's parent id (if any).",
			BodyPath: "parent_tenant_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "properties",
			Usage:    "Arbitrary properties accessible to a template.",
			BodyPath: "properties",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "user-profile",
			Usage:    "A user profile object merged with user profile on send.",
			BodyPath: "user_profile",
		},
	},
	Action:          handleTenantsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"default-preferences": {
		&requestflag.InnerFlag[any]{
			Name:       "default-preferences.items",
			InnerField: "items",
		},
	},
})

var tenantsList = cli.Command{
	Name:    "list",
	Usage:   "Lists the workspace's tenants, each carrying a name, parent tenant, properties,\nand default preferences. Paged.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[*string]{
			Name:      "cursor",
			Usage:     "Continue the pagination with the next cursor",
			QueryPath: "cursor",
		},
		&requestflag.Flag[*int64]{
			Name:      "limit",
			Usage:     "The number of tenants to return \n(defaults to 20, maximum value of 100)",
			Default:   requestflag.Ptr[int64](20),
			QueryPath: "limit",
		},
		&requestflag.Flag[*string]{
			Name:      "parent-tenant-id",
			Usage:     "Filter the list of tenants by parent_id",
			QueryPath: "parent_tenant_id",
		},
	},
	Action:          handleTenantsList,
	HideHelpCommand: true,
}

var tenantsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Deletes a tenant. Its members' workspace-level profiles and preferences live\noutside the tenant and are managed separately.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "tenant-id",
			Required:  true,
			PathParam: "tenant_id",
		},
	},
	Action:          handleTenantsDelete,
	HideHelpCommand: true,
}

var tenantsListUsers = cli.Command{
	Name:    "list-users",
	Usage:   "Returns the users belonging to a tenant with cursor paging. Use it to see who a\ntenant-scoped send will reach.",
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
			Usage:     "The number of accounts to return \n(defaults to 20, maximum value of 100)",
			QueryPath: "limit",
		},
	},
	Action:          handleTenantsListUsers,
	HideHelpCommand: true,
}

func handleTenantsRetrieve(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Tenants.Get(ctx, cmd.Value("tenant-id").(string), options...)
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
		Title:          "tenants retrieve",
		Transform:      transform,
	})
}

func handleTenantsUpdate(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := courier.TenantUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Tenants.Update(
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
		Title:          "tenants update",
		Transform:      transform,
	})
}

func handleTenantsList(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.TenantListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Tenants.List(ctx, params, options...)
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
		Title:          "tenants list",
		Transform:      transform,
	})
}

func handleTenantsDelete(ctx context.Context, cmd *cli.Command) error {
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

	return client.Tenants.Delete(ctx, cmd.Value("tenant-id").(string), options...)
}

func handleTenantsListUsers(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.TenantListUsersParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Tenants.ListUsers(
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
		Title:          "tenants list-users",
		Transform:      transform,
	})
}
