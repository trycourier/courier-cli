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

var usersTokensRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Returns one device token with its provider key, status and status reason, expiry\ndate, and any properties stored alongside it.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-id",
			Required:  true,
			PathParam: "user_id",
		},
		&requestflag.Flag[string]{
			Name:      "token",
			Required:  true,
			PathParam: "token",
		},
	},
	Action:          handleUsersTokensRetrieve,
	HideHelpCommand: true,
}

var usersTokensUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Applies a JSON Patch to a device token, changing its status, expiry, or\nproperties without re-registering it.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-id",
			Required:  true,
			PathParam: "user_id",
		},
		&requestflag.Flag[string]{
			Name:      "token",
			Required:  true,
			PathParam: "token",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "patch",
			Required: true,
			BodyPath: "patch",
		},
	},
	Action:          handleUsersTokensUpdate,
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
			Usage:      "The JSON path specifying the part of the profile to operate on.",
			InnerField: "path",
		},
		&requestflag.InnerFlag[any]{
			Name:       "patch.value",
			Usage:      "The value for the operation. A string for most fields; boolean `false` when disabling token expiration via `expiry_date`, which cannot be expressed as a string.",
			InnerField: "value",
		},
	},
})

var usersTokensList = cli.Command{
	Name:    "list",
	Usage:   "Returns every device token registered for a user, each with its provider key,\nstatus, and expiry date.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-id",
			Required:  true,
			PathParam: "user_id",
		},
	},
	Action:          handleUsersTokensList,
	HideHelpCommand: true,
}

var usersTokensDelete = cli.Command{
	Name:    "delete",
	Usage:   "Deletes one device token for a user, addressed by the token value, so push sends\nno longer target that device.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-id",
			Required:  true,
			PathParam: "user_id",
		},
		&requestflag.Flag[string]{
			Name:      "token",
			Required:  true,
			PathParam: "token",
		},
	},
	Action:          handleUsersTokensDelete,
	HideHelpCommand: true,
}

var usersTokensAddMultiple = requestflag.WithInnerFlags(cli.Command{
	Name:    "add-multiple",
	Usage:   "Replaces a user's device tokens with the list you send. Every stored token that\nisn't in the list is deleted. To add or update one token and keep the rest, use\n`PUT /users/{user_id}/tokens/{token}`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-id",
			Required:  true,
			PathParam: "user_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "token",
			Usage:    "Every device token the user should have after this call.",
			Required: true,
			BodyPath: "tokens",
		},
	},
	Action:          handleUsersTokensAddMultiple,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"token": {
		&requestflag.InnerFlag[string]{
			Name:       "token.token",
			Usage:      "Full body of the token. Must match token in URL path parameter.",
			InnerField: "token",
		},
		&requestflag.InnerFlag[string]{
			Name:       "token.provider-key",
			Usage:      `Allowed values: "firebase-fcm", "apn", "expo", "onesignal".`,
			InnerField: "provider_key",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "token.device",
			Usage:      "Information about the device the token came from.",
			InnerField: "device",
		},
		&requestflag.InnerFlag[any]{
			Name:       "token.expiry-date",
			Usage:      "When the token expires. Accepts a date, or the boolean `false` to disable expiration entirely. ISO 8601 is recommended (for example `2026-10-25T00:00:00.000Z`). A value that cannot be parsed as a date is rejected; it is not treated as \"no expiration\" and does not fall back to the default. `true` is not a supported value. Omit the field to use the default, which expires a token that has not been re-registered for 60 days.",
			InnerField: "expiry_date",
		},
		&requestflag.InnerFlag[any]{
			Name:       "token.properties",
			Usage:      "Properties about the token.",
			InnerField: "properties",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "token.tracking",
			Usage:      "Tracking information about the device the token came from.",
			InnerField: "tracking",
		},
	},
})

var usersTokensAddSingle = requestflag.WithInnerFlags(cli.Command{
	Name:    "add-single",
	Usage:   "Registers one device token for a user against a provider key, overwriting the\ntoken if it already exists. Push sends resolve tokens per user.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "user-id",
			Required:  true,
			PathParam: "user_id",
		},
		&requestflag.Flag[string]{
			Name:      "token",
			Required:  true,
			PathParam: "token",
		},
		&requestflag.Flag[string]{
			Name:     "provider-key",
			Usage:    `Allowed values: "firebase-fcm", "apn", "expo", "onesignal".`,
			Required: true,
			BodyPath: "provider_key",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "device",
			Usage:    "Information about the device the token came from.",
			BodyPath: "device",
		},
		&requestflag.Flag[any]{
			Name:     "expiry-date",
			Usage:    "When the token expires. Accepts a date, or the boolean `false` to disable expiration entirely. ISO 8601 is recommended (for example `2026-10-25T00:00:00.000Z`). A value that cannot be parsed as a date is rejected; it is not treated as \"no expiration\" and does not fall back to the default. `true` is not a supported value. Omit the field to use the default, which expires a token that has not been re-registered for 60 days.",
			BodyPath: "expiry_date",
		},
		&requestflag.Flag[any]{
			Name:     "properties",
			Usage:    "Properties about the token.",
			BodyPath: "properties",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "tracking",
			Usage:    "Tracking information about the device the token came from.",
			BodyPath: "tracking",
		},
	},
	Action:          handleUsersTokensAddSingle,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"device": {
		&requestflag.InnerFlag[*string]{
			Name:       "device.ad-id",
			Usage:      "Id of the advertising identifier",
			InnerField: "ad_id",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "device.app-id",
			Usage:      "Id of the application the token is used for",
			InnerField: "app_id",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "device.device-id",
			Usage:      "Id of the device the token is associated with",
			InnerField: "device_id",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "device.manufacturer",
			Usage:      "The device manufacturer",
			InnerField: "manufacturer",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "device.model",
			Usage:      "The device model",
			InnerField: "model",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "device.platform",
			Usage:      "The device platform i.e. android, ios, web",
			InnerField: "platform",
		},
	},
	"tracking": {
		&requestflag.InnerFlag[*string]{
			Name:       "tracking.ip",
			Usage:      "The IP address of the device",
			InnerField: "ip",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "tracking.lat",
			Usage:      "The latitude of the device",
			InnerField: "lat",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "tracking.long",
			Usage:      "The longitude of the device",
			InnerField: "long",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "tracking.os-version",
			Usage:      "The operating system version",
			InnerField: "os_version",
		},
	},
})

func handleUsersTokensRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("token") && len(unusedArgs) > 0 {
		cmd.Set("token", unusedArgs[0])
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

	params := courier.UserTokenGetParams{
		UserID: cmd.Value("user-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Users.Tokens.Get(
		ctx,
		cmd.Value("token").(string),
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
		Title:          "users:tokens retrieve",
		Transform:      transform,
	})
}

func handleUsersTokensUpdate(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("token") && len(unusedArgs) > 0 {
		cmd.Set("token", unusedArgs[0])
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

	params := courier.UserTokenUpdateParams{
		UserID: cmd.Value("user-id").(string),
	}

	return client.Users.Tokens.Update(
		ctx,
		cmd.Value("token").(string),
		params,
		options...,
	)
}

func handleUsersTokensList(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("user-id") && len(unusedArgs) > 0 {
		cmd.Set("user-id", unusedArgs[0])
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
	_, err = client.Users.Tokens.List(ctx, cmd.Value("user-id").(string), options...)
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
		Title:          "users:tokens list",
		Transform:      transform,
	})
}

func handleUsersTokensDelete(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("token") && len(unusedArgs) > 0 {
		cmd.Set("token", unusedArgs[0])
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

	params := courier.UserTokenDeleteParams{
		UserID: cmd.Value("user-id").(string),
	}

	return client.Users.Tokens.Delete(
		ctx,
		cmd.Value("token").(string),
		params,
		options...,
	)
}

func handleUsersTokensAddMultiple(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("user-id") && len(unusedArgs) > 0 {
		cmd.Set("user-id", unusedArgs[0])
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

	params := courier.UserTokenAddMultipleParams{}

	return client.Users.Tokens.AddMultiple(
		ctx,
		cmd.Value("user-id").(string),
		params,
		options...,
	)
}

func handleUsersTokensAddSingle(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("token") && len(unusedArgs) > 0 {
		cmd.Set("token", unusedArgs[0])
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

	params := courier.UserTokenAddSingleParams{
		UserID: cmd.Value("user-id").(string),
	}

	return client.Users.Tokens.AddSingle(
		ctx,
		cmd.Value("token").(string),
		params,
		options...,
	)
}
