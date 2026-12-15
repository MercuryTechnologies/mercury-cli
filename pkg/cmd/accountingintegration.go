// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/MercuryTechnologies/mercury-cli/internal/apiquery"
	"github.com/MercuryTechnologies/mercury-go"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var accountingIntegrationGet = cli.Command{
	Name:            "get",
	Usage:           "Read which ERP is connected before syncing. Returns the platform (QuickBooks,\nXero, NetSuite, or none), onboarding status, connection health, whether it needs\na reconnect or a subscription renewal, whether sync is paused, and whether auto\nsync is on and how often it runs (daily or weekly). When auto sync is on,\nreviewed rows go out on the next run and a sync call is optional. Call this for\nthe connection, its health, or the auto sync setting.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleAccountingIntegrationGet,
	HideHelpCommand: true,
}

func handleAccountingIntegrationGet(ctx context.Context, cmd *cli.Command) error {
	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatRepeat,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Accounting.Integration.Get(ctx, options...)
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
		Title:          "accounting:integration get",
		Transform:      transform,
	})
}
