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

var messagesRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Returns a sent message's status, recipient, event, and per-provider delivery\ndetail, with timestamps for enqueued, sent, delivered, opened, and clicked. A\nmessage held by `delay` returns 404 until it is sent. To stop one, pass the\n`requestId` the send returned to the cancel endpoint.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "message-id",
			Required:  true,
			PathParam: "message_id",
		},
	},
	Action:          handleMessagesRetrieve,
	HideHelpCommand: true,
}

var messagesList = cli.Command{
	Name:    "list",
	Usage:   "Returns previously sent messages, most recent first, each carrying its status,\nrecipient, channel, and provider. Paged by cursor.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[*bool]{
			Name:      "archived",
			Usage:     "Filters on archive state. `true` returns only archived messages, and `false` returns only messages that are not archived. Leave it out to return both.",
			QueryPath: "archived",
		},
		&requestflag.Flag[*string]{
			Name:      "cursor",
			Usage:     "A unique identifier that allows for fetching the next set of messages.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[*string]{
			Name:      "enqueued-after",
			Usage:     "The enqueued datetime of a message to filter out messages received before.",
			QueryPath: "enqueued_after",
		},
		&requestflag.Flag[*string]{
			Name:      "event",
			Usage:     "A unique identifier representing the event that was used to send the event.",
			QueryPath: "event",
		},
		&requestflag.Flag[*string]{
			Name:      "list",
			Usage:     "A unique identifier representing the list the message was sent to.",
			QueryPath: "list",
		},
		&requestflag.Flag[*string]{
			Name:      "message-id",
			Usage:     "A unique identifier representing the message_id returned from either /send or /send/list.",
			QueryPath: "messageId",
		},
		&requestflag.Flag[*string]{
			Name:      "notification",
			Usage:     "A unique identifier representing the notification that was used to send the event.",
			QueryPath: "notification",
		},
		&requestflag.Flag[[]string]{
			Name:      "provider",
			Usage:     "The key assocated to the provider you want to filter on. E.g., sendgrid, inbox, twilio, slack, msteams, etc. Allows multiple values to be set in query parameters.",
			QueryPath: "provider",
		},
		&requestflag.Flag[*string]{
			Name:      "recipient",
			Usage:     "The recipient's user id or email address. Matches either.",
			QueryPath: "recipient",
		},
		&requestflag.Flag[[]string]{
			Name:      "status",
			Usage:     "An indicator of the current status of the message. Allows multiple values to be set in query parameters.",
			QueryPath: "status",
		},
		&requestflag.Flag[[]string]{
			Name:      "tag",
			Usage:     "A tag placed in the metadata.tags during a notification send. Allows multiple values to be set in query parameters.",
			QueryPath: "tag",
		},
		&requestflag.Flag[*string]{
			Name:      "tags",
			Usage:     "A comma delimited list of 'tags'. Messages will be returned if they match any of the tags passed in.",
			QueryPath: "tags",
		},
		&requestflag.Flag[*string]{
			Name:      "tenant-id",
			Usage:     "Messages sent with the context of a Tenant",
			QueryPath: "tenant_id",
		},
		&requestflag.Flag[*string]{
			Name:      "trace-id",
			Usage:     "The unique identifier used to trace the requests",
			QueryPath: "traceId",
		},
	},
	Action:          handleMessagesList,
	HideHelpCommand: true,
}

var messagesCancel = cli.Command{
	Name:    "cancel",
	Usage:   "Cancels a message that is still in the delivery pipeline and returns the message\nrecord with its resulting canceled or failed status.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "message-id",
			Required:  true,
			PathParam: "message_id",
		},
	},
	Action:          handleMessagesCancel,
	HideHelpCommand: true,
}

var messagesContent = cli.Command{
	Name:    "content",
	Usage:   "Returns the rendered content Courier delivered for a message, broken out per\nchannel, to confirm what the recipient received.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "message-id",
			Required:  true,
			PathParam: "message_id",
		},
	},
	Action:          handleMessagesContent,
	HideHelpCommand: true,
}

var messagesHistory = cli.Command{
	Name:    "history",
	Usage:   "Returns the ordered event history for a sent message, one entry per status\ntransition with its timestamp.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "message-id",
			Required:  true,
			PathParam: "message_id",
		},
		&requestflag.Flag[*string]{
			Name:      "type",
			Usage:     "A supported Message History type that will filter the events returned.",
			QueryPath: "type",
		},
	},
	Action:          handleMessagesHistory,
	HideHelpCommand: true,
}

var messagesResend = cli.Command{
	Name:    "resend",
	Usage:   "Resends a previously sent message to the same recipient and content, returning a\nnew messageId. The original send request is not modified.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "message-id",
			Required:  true,
			PathParam: "message_id",
		},
	},
	Action:          handleMessagesResend,
	HideHelpCommand: true,
}

func handleMessagesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("message-id") && len(unusedArgs) > 0 {
		cmd.Set("message-id", unusedArgs[0])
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
	_, err = client.Messages.Get(ctx, cmd.Value("message-id").(string), options...)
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
		Title:          "messages retrieve",
		Transform:      transform,
	})
}

func handleMessagesList(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.MessageListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messages.List(ctx, params, options...)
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
		Title:          "messages list",
		Transform:      transform,
	})
}

func handleMessagesCancel(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("message-id") && len(unusedArgs) > 0 {
		cmd.Set("message-id", unusedArgs[0])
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
	_, err = client.Messages.Cancel(ctx, cmd.Value("message-id").(string), options...)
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
		Title:          "messages cancel",
		Transform:      transform,
	})
}

func handleMessagesContent(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("message-id") && len(unusedArgs) > 0 {
		cmd.Set("message-id", unusedArgs[0])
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
	_, err = client.Messages.Content(ctx, cmd.Value("message-id").(string), options...)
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
		Title:          "messages content",
		Transform:      transform,
	})
}

func handleMessagesHistory(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("message-id") && len(unusedArgs) > 0 {
		cmd.Set("message-id", unusedArgs[0])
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

	params := courier.MessageHistoryParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Messages.History(
		ctx,
		cmd.Value("message-id").(string),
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
		Title:          "messages history",
		Transform:      transform,
	})
}

func handleMessagesResend(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("message-id") && len(unusedArgs) > 0 {
		cmd.Set("message-id", unusedArgs[0])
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
	_, err = client.Messages.Resend(ctx, cmd.Value("message-id").(string), options...)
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
		Title:          "messages resend",
		Transform:      transform,
	})
}
