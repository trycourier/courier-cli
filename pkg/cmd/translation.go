// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/trycourier/courier-cli/v6/internal/apiquery"
	"github.com/trycourier/courier-cli/v6/internal/requestflag"
	"github.com/trycourier/courier-go/v4"
	"github.com/urfave/cli/v3"
)

var translationsUpdate = cli.Command{
	Name:    "update",
	Usage:   "Uploads the translation strings for one domain and locale. Courier uses them to\nrender localized content for recipients in that locale.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "domain",
			Required:  true,
			PathParam: "domain",
		},
		&requestflag.Flag[string]{
			Name:      "locale",
			Required:  true,
			PathParam: "locale",
		},
		&requestflag.Flag[string]{
			Name:     "body",
			Required: true,
			BodyRoot: true,
		},
	},
	Action:          handleTranslationsUpdate,
	HideHelpCommand: true,
}

func handleTranslationsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := courier.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("locale") && len(unusedArgs) > 0 {
		cmd.Set("locale", unusedArgs[0])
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

	params := courier.TranslationUpdateParams{
		Domain: cmd.Value("domain").(string),
	}

	return client.Translations.Update(
		ctx,
		cmd.Value("locale").(string),
		params,
		options...,
	)
}
