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

var bulkAddUsers = requestflag.WithInnerFlags(cli.Command{
	Name:    "add-users",
	Usage:   "Ingest user data into a Bulk Job.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "job-id",
			Required:  true,
			PathParam: "job_id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "user",
			Required: true,
			BodyPath: "users",
		},
	},
	Action:          handleBulkAddUsers,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"user": {
		&requestflag.InnerFlag[any]{
			Name:       "user.data",
			Usage:      "User-specific data that will be merged with message.data",
			InnerField: "data",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "user.preferences",
			InnerField: "preferences",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "user.profile",
			Usage:      "User profile information. For email-based bulk jobs, `profile.email` is required \nfor provider routing to determine if the message can be delivered. The email \naddress should be provided here rather than in `to.email`.\n",
			InnerField: "profile",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "user.recipient",
			Usage:      "The user's ID. With `message.event`, this is who the message goes to. With `message.message`, the message goes to `to`.",
			InnerField: "recipient",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "user.to",
			InnerField: "to",
		},
	},
})

var bulkCreateJob = requestflag.WithInnerFlags(cli.Command{
	Name:    "create-job",
	Usage:   "Creates a bulk job that sends one message to many users.\n`{\"message\": {\"event\": \"...\"}}` sends the template an event maps to, to each\nuser's `recipient`. To send a send-style message to each user's `to` instead,\nadd `message.message` with a `template` or `content`: the job then ignores\n`message.event`, which is still required. Add users with `POST /bulk/{job_id}`,\nthen start the job with `POST /bulk/{job_id}/run`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "message",
			Usage:    "The message every user in the job gets. By default the job sends the template that `event` maps to, to each user's `recipient`. Set `message` instead to send a send-style message (a `template` or `content`) to each user's `to`. `event` is still required then, but ignored.",
			Required: true,
			BodyPath: "message",
		},
	},
	Action:          handleBulkCreateJob,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"message": {
		&requestflag.InnerFlag[string]{
			Name:       "message.event",
			Usage:      "An event ID mapped to a template (for example `welcome-email`), or a template ID. Ignored when `message` is set.",
			InnerField: "event",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "message.brand",
			InnerField: "brand",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "message.content",
			Usage:      "Ignored. To send Elemental content, put it in `message.content` instead of setting `event`.",
			InnerField: "content",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "message.data",
			InnerField: "data",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "message.locale",
			InnerField: "locale",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "message.message",
			Usage:      "A send-style message to send to each user's `to`. When set, the job sends this and ignores `event`.",
			InnerField: "message",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "message.override",
			InnerField: "override",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "message.template",
			Usage:      "Ignored. To send a template, put it in `message.template` instead of setting `event`.",
			InnerField: "template",
		},
	},
})

var bulkListUsers = cli.Command{
	Name:    "list-users",
	Usage:   "Returns the users ingested into a bulk job with paging, each carrying the status\nCourier recorded for it and the id of the message it produced.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "job-id",
			Required:  true,
			PathParam: "job_id",
		},
		&requestflag.Flag[*string]{
			Name:      "cursor",
			Usage:     "A unique identifier that allows for fetching the next set of users added to the bulk job",
			QueryPath: "cursor",
		},
	},
	Action:          handleBulkListUsers,
	HideHelpCommand: true,
}

var bulkRetrieveJob = cli.Command{
	Name:    "retrieve-job",
	Usage:   "Returns a bulk job's message definition, its status — CREATED, PROCESSING,\nCOMPLETED, or ERROR — and running counts of users received, messages enqueued,\nand failures. Poll it to follow a job through to completion.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "job-id",
			Required:  true,
			PathParam: "job_id",
		},
	},
	Action:          handleBulkRetrieveJob,
	HideHelpCommand: true,
}

var bulkRunJob = cli.Command{
	Name:    "run-job",
	Usage:   "Starts processing a bulk job, sending to every user ingested into it. Returns\n202 Accepted at once. The job runs asynchronously, so poll the job to watch its\nstatus and counts.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "job-id",
			Required:  true,
			PathParam: "job_id",
		},
	},
	Action:          handleBulkRunJob,
	HideHelpCommand: true,
}

func handleBulkAddUsers(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("job-id") && len(unusedArgs) > 0 {
		cmd.Set("job-id", unusedArgs[0])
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

	params := courier.BulkAddUsersParams{}

	return client.Bulk.AddUsers(
		ctx,
		cmd.Value("job-id").(string),
		params,
		options...,
	)
}

func handleBulkCreateJob(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.BulkNewJobParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Bulk.NewJob(ctx, params, options...)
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
		Title:          "bulk create-job",
		Transform:      transform,
	})
}

func handleBulkListUsers(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("job-id") && len(unusedArgs) > 0 {
		cmd.Set("job-id", unusedArgs[0])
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

	params := courier.BulkListUsersParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Bulk.ListUsers(
		ctx,
		cmd.Value("job-id").(string),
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
		Title:          "bulk list-users",
		Transform:      transform,
	})
}

func handleBulkRetrieveJob(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("job-id") && len(unusedArgs) > 0 {
		cmd.Set("job-id", unusedArgs[0])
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
	_, err = client.Bulk.GetJob(ctx, cmd.Value("job-id").(string), options...)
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
		Title:          "bulk retrieve-job",
		Transform:      transform,
	})
}

func handleBulkRunJob(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("job-id") && len(unusedArgs) > 0 {
		cmd.Set("job-id", unusedArgs[0])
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

	return client.Bulk.RunJob(ctx, cmd.Value("job-id").(string), options...)
}
