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

var listsSubscriptionsList = cli.Command{
	Name:    "list",
	Usage:   "Returns the users subscribed to a list with paging, each with the preferences\nrecorded for that subscription.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "list-id",
			Required:  true,
			PathParam: "list_id",
		},
		&requestflag.Flag[*string]{
			Name:      "cursor",
			Usage:     "A unique identifier that allows for fetching the next set of list subscriptions",
			QueryPath: "cursor",
		},
	},
	Action:          handleListsSubscriptionsList,
	HideHelpCommand: true,
}

var listsSubscriptionsAdd = requestflag.WithInnerFlags(cli.Command{
	Name:    "add",
	Usage:   "Subscribes additional users to the list, without modifying existing\nsubscriptions. A user who is already subscribed keeps their stored subscription\npreferences, and any preferences you send for them are merged into the stored\nones: each notification you include is updated, and the others stay as they are.\nIf the list does not exist, it will be automatically created. Returns 409 if the\nlist is archived, or if a subscription keeps changing while it is being updated.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "list-id",
			Required:  true,
			PathParam: "list_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "recipient",
			Required: true,
			BodyPath: "recipients",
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
	Action:          handleListsSubscriptionsAdd,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"recipient": {
		&requestflag.InnerFlag[string]{
			Name:       "recipient.recipient-id",
			InnerField: "recipientId",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "recipient.preferences",
			InnerField: "preferences",
		},
	},
})

var listsSubscriptionsSubscribe = requestflag.WithInnerFlags(cli.Command{
	Name:    "subscribe",
	Usage:   "Subscribes the users to the list, overwriting existing subscriptions. If the\nlist does not exist, it will be automatically created.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "list-id",
			Required:  true,
			PathParam: "list_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "recipient",
			Required: true,
			BodyPath: "recipients",
		},
	},
	Action:          handleListsSubscriptionsSubscribe,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"recipient": {
		&requestflag.InnerFlag[string]{
			Name:       "recipient.recipient-id",
			InnerField: "recipientId",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "recipient.preferences",
			InnerField: "preferences",
		},
	},
})

var listsSubscriptionsSubscribeUser = requestflag.WithInnerFlags(cli.Command{
	Name:    "subscribe-user",
	Usage:   "Subscribes one user to a list, creating the list if it does not yet exist.\nOptional preferences apply to this subscription only.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "list-id",
			Required:  true,
			PathParam: "list_id",
		},
		&requestflag.Flag[string]{
			Name:      "user-id",
			Required:  true,
			PathParam: "user_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "preferences",
			BodyPath: "preferences",
		},
	},
	Action:          handleListsSubscriptionsSubscribeUser,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"preferences": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "preferences.categories",
			InnerField: "categories",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "preferences.notifications",
			InnerField: "notifications",
		},
	},
})

var listsSubscriptionsUnsubscribeUser = cli.Command{
	Name:    "unsubscribe-user",
	Usage:   "Removes one user's subscription to a list, addressed by list id and user id. The\nuser's profile and other subscriptions are separate resources.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "list-id",
			Required:  true,
			PathParam: "list_id",
		},
		&requestflag.Flag[string]{
			Name:      "user-id",
			Required:  true,
			PathParam: "user_id",
		},
	},
	Action:          handleListsSubscriptionsUnsubscribeUser,
	HideHelpCommand: true,
}

func handleListsSubscriptionsList(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("list-id") && len(unusedArgs) > 0 {
		cmd.Set("list-id", unusedArgs[0])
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

	params := courier.ListSubscriptionListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Lists.Subscriptions.List(
		ctx,
		cmd.Value("list-id").(string),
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
		Title:          "lists:subscriptions list",
		Transform:      transform,
	})
}

func handleListsSubscriptionsAdd(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("list-id") && len(unusedArgs) > 0 {
		cmd.Set("list-id", unusedArgs[0])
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

	params := courier.ListSubscriptionAddParams{}

	return client.Lists.Subscriptions.Add(
		ctx,
		cmd.Value("list-id").(string),
		params,
		options...,
	)
}

func handleListsSubscriptionsSubscribe(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("list-id") && len(unusedArgs) > 0 {
		cmd.Set("list-id", unusedArgs[0])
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

	params := courier.ListSubscriptionSubscribeParams{}

	return client.Lists.Subscriptions.Subscribe(
		ctx,
		cmd.Value("list-id").(string),
		params,
		options...,
	)
}

func handleListsSubscriptionsSubscribeUser(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.ListSubscriptionSubscribeUserParams{
		ListID: cmd.Value("list-id").(string),
	}

	return client.Lists.Subscriptions.SubscribeUser(
		ctx,
		cmd.Value("user-id").(string),
		params,
		options...,
	)
}

func handleListsSubscriptionsUnsubscribeUser(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.ListSubscriptionUnsubscribeUserParams{
		ListID: cmd.Value("list-id").(string),
	}

	return client.Lists.Subscriptions.UnsubscribeUser(
		ctx,
		cmd.Value("user-id").(string),
		params,
		options...,
	)
}
