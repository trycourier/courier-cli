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

var journeysTemplatesCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Create a notification template scoped to this journey. Defaults to `DRAFT`\nstate; pass `state: \"PUBLISHED\"` to publish on create.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:     "channel",
			Required: true,
			BodyPath: "channel",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "notification",
			Required: true,
			BodyPath: "notification",
		},
		&requestflag.Flag[string]{
			Name:     "provider-key",
			BodyPath: "providerKey",
		},
		&requestflag.Flag[string]{
			Name:     "state",
			BodyPath: "state",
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
	Action:          handleJourneysTemplatesCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"notification": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "notification.brand",
			InnerField: "brand",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "notification.content",
			InnerField: "content",
		},
		&requestflag.InnerFlag[string]{
			Name:       "notification.name",
			InnerField: "name",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "notification.subscription",
			InnerField: "subscription",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "notification.tags",
			InnerField: "tags",
		},
	},
})

var journeysTemplatesRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Returns a journey's own notification template with its name, brand, subscription\ntopic, and content. Defaults to the published version. Pass `version: draft` for\na template that was never published.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:      "notification-id",
			Required:  true,
			PathParam: "notificationId",
		},
		&requestflag.Flag[string]{
			Name:      "version",
			Usage:     `Version to retrieve. One of "draft", "published", or a version string like "v001". Defaults to "published", so a template that was never published needs "draft".`,
			QueryPath: "version",
		},
	},
	Action:          handleJourneysTemplatesRetrieve,
	HideHelpCommand: true,
}

var journeysTemplatesList = cli.Command{
	Name:    "list",
	Usage:   "List notification templates scoped to this journey. Journey-scoped notification\ntemplates can only be referenced from `send` nodes within the same journey.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Pagination cursor from a prior response.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Page size. Minimum 1, maximum 100.",
			QueryPath: "limit",
		},
	},
	Action:          handleJourneysTemplatesList,
	HideHelpCommand: true,
}

var journeysTemplatesArchive = cli.Command{
	Name:    "archive",
	Usage:   "Archives one journey's notification template, preventing further sends. Detach\nany send node referencing it beforehand.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:      "notification-id",
			Required:  true,
			PathParam: "notificationId",
		},
	},
	Action:          handleJourneysTemplatesArchive,
	HideHelpCommand: true,
}

var journeysTemplatesListVersions = cli.Command{
	Name:    "list-versions",
	Usage:   "Lists the published versions of a template that belongs to a journey, most\nrecent first. Paged by cursor.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:      "notification-id",
			Required:  true,
			PathParam: "notificationId",
		},
	},
	Action:          handleJourneysTemplatesListVersions,
	HideHelpCommand: true,
}

var journeysTemplatesPublish = cli.Command{
	Name:    "publish",
	Usage:   "Publishes a journey-scoped template's draft as a new version. Pass a version\ninstead to roll back the template to an earlier publish.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:      "notification-id",
			Required:  true,
			PathParam: "notificationId",
		},
		&requestflag.Flag[string]{
			Name:     "version",
			BodyPath: "version",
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
	Action:          handleJourneysTemplatesPublish,
	HideHelpCommand: true,
}

var journeysTemplatesPutContent = requestflag.WithInnerFlags(cli.Command{
	Name:    "put-content",
	Usage:   "Replace the elemental content of a journey-scoped notification template.\nOverwrites all elements in the template draft with the provided content.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:      "notification-id",
			Required:  true,
			PathParam: "notificationId",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "content",
			Usage:    "Elemental content payload. The server defaults `version` when omitted.",
			Required: true,
			BodyPath: "content",
		},
		&requestflag.Flag[string]{
			Name:     "state",
			Usage:    "Template state. Defaults to `DRAFT`.",
			Default:  "DRAFT",
			BodyPath: "state",
		},
	},
	Action:          handleJourneysTemplatesPutContent,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"content": {
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "content.elements",
			InnerField: "elements",
		},
		&requestflag.InnerFlag[string]{
			Name:       "content.version",
			Usage:      "Content version identifier (e.g., `2022-01-01`). Optional; server defaults when omitted.",
			InnerField: "version",
		},
	},
})

var journeysTemplatesPutLocale = requestflag.WithInnerFlags(cli.Command{
	Name:    "put-locale",
	Usage:   "Set locale-specific content overrides for a journey-scoped notification\ntemplate. Each element override must reference an existing element by ID.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:      "notification-id",
			Required:  true,
			PathParam: "notificationId",
		},
		&requestflag.Flag[string]{
			Name:      "locale-id",
			Required:  true,
			PathParam: "localeId",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "element",
			Usage:    "Elements with locale-specific content overrides.",
			Required: true,
			BodyPath: "elements",
		},
		&requestflag.Flag[string]{
			Name:     "state",
			Usage:    "Template state. Defaults to `DRAFT`.",
			Default:  "DRAFT",
			BodyPath: "state",
		},
	},
	Action:          handleJourneysTemplatesPutLocale,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"element": {
		&requestflag.InnerFlag[string]{
			Name:       "element.id",
			Usage:      "Target element ID.",
			InnerField: "id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "element.content",
			Usage:      "Localized text.",
			InnerField: "content",
		},
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "element.elements",
			Usage:      "Localized child elements.",
			InnerField: "elements",
		},
		&requestflag.InnerFlag[string]{
			Name:       "element.href",
			Usage:      "Localized link.",
			InnerField: "href",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "element.raw",
			Usage:      "Localized raw channel content.",
			InnerField: "raw",
		},
		&requestflag.InnerFlag[string]{
			Name:       "element.src",
			Usage:      "Localized image source.",
			InnerField: "src",
		},
		&requestflag.InnerFlag[string]{
			Name:       "element.title",
			Usage:      "Localized title, for a meta element.",
			InnerField: "title",
		},
	},
})

var journeysTemplatesReplace = requestflag.WithInnerFlags(cli.Command{
	Name:    "replace",
	Usage:   "Replaces the draft content of one journey's notification template. Publish it\nbefore send nodes referencing it render the change.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:      "notification-id",
			Required:  true,
			PathParam: "notificationId",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "notification",
			Required: true,
			BodyPath: "notification",
		},
		&requestflag.Flag[string]{
			Name:     "state",
			BodyPath: "state",
		},
	},
	Action:          handleJourneysTemplatesReplace,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"notification": {
		&requestflag.InnerFlag[map[string]any]{
			Name:       "notification.brand",
			InnerField: "brand",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "notification.content",
			InnerField: "content",
		},
		&requestflag.InnerFlag[string]{
			Name:       "notification.name",
			InnerField: "name",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "notification.subscription",
			InnerField: "subscription",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "notification.tags",
			InnerField: "tags",
		},
	},
})

var journeysTemplatesRetrieveContent = cli.Command{
	Name:    "retrieve-content",
	Usage:   "Returns the Elemental elements and version of a journey-scoped template's\ncontent. Compare versions to see what changed between publishes.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "template-id",
			Required:  true,
			PathParam: "templateId",
		},
		&requestflag.Flag[string]{
			Name:      "notification-id",
			Required:  true,
			PathParam: "notificationId",
		},
		&requestflag.Flag[string]{
			Name:      "version",
			Usage:     "Accepts `draft`, `published`, or a version string (e.g., `v001`). Defaults to `published`.",
			QueryPath: "version",
		},
	},
	Action:          handleJourneysTemplatesRetrieveContent,
	HideHelpCommand: true,
}

func handleJourneysTemplatesCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.JourneyTemplateNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Journeys.Templates.New(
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
		Title:          "journeys:templates create",
		Transform:      transform,
	})
}

func handleJourneysTemplatesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("notification-id") && len(unusedArgs) > 0 {
		cmd.Set("notification-id", unusedArgs[0])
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

	params := courier.JourneyTemplateGetParams{
		TemplateID: cmd.Value("template-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Journeys.Templates.Get(
		ctx,
		cmd.Value("notification-id").(string),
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
		Title:          "journeys:templates retrieve",
		Transform:      transform,
	})
}

func handleJourneysTemplatesList(ctx context.Context, cmd *cli.Command) error {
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

	params := courier.JourneyTemplateListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Journeys.Templates.List(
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
		Title:          "journeys:templates list",
		Transform:      transform,
	})
}

func handleJourneysTemplatesArchive(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("notification-id") && len(unusedArgs) > 0 {
		cmd.Set("notification-id", unusedArgs[0])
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

	params := courier.JourneyTemplateArchiveParams{
		TemplateID: cmd.Value("template-id").(string),
	}

	return client.Journeys.Templates.Archive(
		ctx,
		cmd.Value("notification-id").(string),
		params,
		options...,
	)
}

func handleJourneysTemplatesListVersions(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("notification-id") && len(unusedArgs) > 0 {
		cmd.Set("notification-id", unusedArgs[0])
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

	params := courier.JourneyTemplateListVersionsParams{
		TemplateID: cmd.Value("template-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Journeys.Templates.ListVersions(
		ctx,
		cmd.Value("notification-id").(string),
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
		Title:          "journeys:templates list-versions",
		Transform:      transform,
	})
}

func handleJourneysTemplatesPublish(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("notification-id") && len(unusedArgs) > 0 {
		cmd.Set("notification-id", unusedArgs[0])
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

	params := courier.JourneyTemplatePublishParams{
		TemplateID: cmd.Value("template-id").(string),
	}

	return client.Journeys.Templates.Publish(
		ctx,
		cmd.Value("notification-id").(string),
		params,
		options...,
	)
}

func handleJourneysTemplatesPutContent(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("notification-id") && len(unusedArgs) > 0 {
		cmd.Set("notification-id", unusedArgs[0])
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

	params := courier.JourneyTemplatePutContentParams{
		TemplateID: cmd.Value("template-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Journeys.Templates.PutContent(
		ctx,
		cmd.Value("notification-id").(string),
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
		Title:          "journeys:templates put-content",
		Transform:      transform,
	})
}

func handleJourneysTemplatesPutLocale(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("locale-id") && len(unusedArgs) > 0 {
		cmd.Set("locale-id", unusedArgs[0])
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

	params := courier.JourneyTemplatePutLocaleParams{
		TemplateID:     cmd.Value("template-id").(string),
		NotificationID: cmd.Value("notification-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Journeys.Templates.PutLocale(
		ctx,
		cmd.Value("locale-id").(string),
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
		Title:          "journeys:templates put-locale",
		Transform:      transform,
	})
}

func handleJourneysTemplatesReplace(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("notification-id") && len(unusedArgs) > 0 {
		cmd.Set("notification-id", unusedArgs[0])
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

	params := courier.JourneyTemplateReplaceParams{
		TemplateID: cmd.Value("template-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Journeys.Templates.Replace(
		ctx,
		cmd.Value("notification-id").(string),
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
		Title:          "journeys:templates replace",
		Transform:      transform,
	})
}

func handleJourneysTemplatesRetrieveContent(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("notification-id") && len(unusedArgs) > 0 {
		cmd.Set("notification-id", unusedArgs[0])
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

	params := courier.JourneyTemplateGetContentParams{
		TemplateID: cmd.Value("template-id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Journeys.Templates.GetContent(
		ctx,
		cmd.Value("notification-id").(string),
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
		Title:          "journeys:templates retrieve-content",
		Transform:      transform,
	})
}
