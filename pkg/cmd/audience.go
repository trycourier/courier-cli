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

var audiencesRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Returns one audience with its name, description, and the filter and AND or OR\noperator that decide which users belong to it.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "audience-id",
			Required:  true,
			PathParam: "audience_id",
		},
	},
	Action:          handleAudiencesRetrieve,
	HideHelpCommand: true,
}

var audiencesUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Creates or replaces an audience from a filter and an AND or OR operator.\nMembership recalculates automatically as profiles change.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "audience-id",
			Required:  true,
			PathParam: "audience_id",
		},
		&requestflag.Flag[*string]{
			Name:     "description",
			Usage:    "A description of the audience",
			BodyPath: "description",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "filter",
			Usage:    "The audience's filter: a group of rules (`operator` and `filters`), or a single condition (`operator`, `path` and `value`).",
			BodyPath: "filter",
		},
		&requestflag.Flag[*string]{
			Name:     "name",
			Usage:    "The name of the audience",
			BodyPath: "name",
		},
		&requestflag.Flag[*string]{
			Name:     "operator",
			Usage:    "The logical operator (AND/OR) combining the top-level `filter.filters`. Convenience alias for `filter.operator`: if set, it is applied to the top-level filter group. Prefer setting `operator` directly inside `filter`.",
			BodyPath: "operator",
		},
	},
	Action:          handleAudiencesUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "filter.filters",
			Usage:      "Array of filter rules (single conditions or nested groups). Used for a group.",
			InnerField: "filters",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.operator",
			Usage:      "For a group, the logical operator (AND/OR) combining the rules in `filters`. Required when `filters` contains more than one rule. If omitted, the top-level `operator` field on the request is used instead. For a single condition, a comparison operator such as `EQ` or `GT`.",
			InnerField: "operator",
		},
		&requestflag.InnerFlag[string]{
			Name:       "filter.path",
			Usage:      "The attribute path from the user profile to filter on. Used for a single condition.",
			InnerField: "path",
		},
		&requestflag.InnerFlag[any]{
			Name:       "filter.value",
			Usage:      "The value to compare against: a string, number or boolean. Send numbers and booleans as JSON numbers and booleans, because `EQ` compares types too, so `\"true\"` doesn't match `true`. Required for single filter conditions, not used for nested filter groups.",
			InnerField: "value",
		},
	},
})

var audiencesList = cli.Command{
	Name:    "list",
	Usage:   "Returns the audiences in the workspace with paging. Audiences are filter-based\ngroups that recalculate as user profiles change.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[*string]{
			Name:      "cursor",
			Usage:     "A unique identifier that allows for fetching the next set of audiences",
			QueryPath: "cursor",
		},
	},
	Action:          handleAudiencesList,
	HideHelpCommand: true,
}

var audiencesDelete = cli.Command{
	Name:    "delete",
	Usage:   "Deletes an audience permanently, so update any caller sending to it by audience\nid first. Those sends fail once the audience is gone.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "audience-id",
			Required:  true,
			PathParam: "audience_id",
		},
	},
	Action:          handleAudiencesDelete,
	HideHelpCommand: true,
}

var audiencesListMembers = cli.Command{
	Name:    "list-members",
	Usage:   "Returns the users currently matching an audience filter, with paging. Membership\nis recalculated, so results shift as profiles change.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "audience-id",
			Required:  true,
			PathParam: "audience_id",
		},
		&requestflag.Flag[*string]{
			Name:      "cursor",
			Usage:     "A unique identifier that allows for fetching the next set of members",
			QueryPath: "cursor",
		},
	},
	Action:          handleAudiencesListMembers,
	HideHelpCommand: true,
}

func handleAudiencesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("audience-id") && len(unusedArgs) > 0 {
		cmd.Set("audience-id", unusedArgs[0])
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
	_, err = client.Audiences.Get(ctx, cmd.Value("audience-id").(string), options...)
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
		Title:          "audiences retrieve",
		Transform:      transform,
	})
}

func handleAudiencesUpdate(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("audience-id") && len(unusedArgs) > 0 {
		cmd.Set("audience-id", unusedArgs[0])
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

	params := courier.AudienceUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Audiences.Update(
		ctx,
		cmd.Value("audience-id").(string),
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
		Title:          "audiences update",
		Transform:      transform,
	})
}

func handleAudiencesList(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.AudienceListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Audiences.List(ctx, params, options...)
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
		Title:          "audiences list",
		Transform:      transform,
	})
}

func handleAudiencesDelete(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("audience-id") && len(unusedArgs) > 0 {
		cmd.Set("audience-id", unusedArgs[0])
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

	return client.Audiences.Delete(ctx, cmd.Value("audience-id").(string), options...)
}

func handleAudiencesListMembers(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("audience-id") && len(unusedArgs) > 0 {
		cmd.Set("audience-id", unusedArgs[0])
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

	params := courier.AudienceListMembersParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Audiences.ListMembers(
		ctx,
		cmd.Value("audience-id").(string),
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
		Title:          "audiences list-members",
		Transform:      transform,
	})
}
