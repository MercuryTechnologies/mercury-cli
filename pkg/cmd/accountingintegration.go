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
	Usage:           "Read which ERP is connected before syncing, and which ledger a categorization\nshould go to. Returns the platform (QuickBooks, Xero, NetSuite, or none),\nonboarding status, connection health, whether it needs a reconnect or a\nsubscription renewal, whether sync is paused, whether auto sync is on and how\noften it runs (daily or weekly), and `activeGeneralLedger` (`books`,\n`thirdPartyErp`, or null). A Books instance can exist while a third-party ERP is\nactive. Categorize on `activeGeneralLedger`. When auto sync is on, reviewed rows\ngo out on the next run and a sync call is optional. Call this for the\nconnection, its health, the auto sync setting, or the active ledger.",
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
