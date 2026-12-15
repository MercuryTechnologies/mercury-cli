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

var accountingSyncErrorsGet = cli.Command{
	Name:            "get",
	Usage:           "Return how many transactions failed to sync, grouped by the reason shown on the\ntransaction. Each group has that message, where the failure came from (platform,\nrutter, mercury, or unknown), and the count. The message is the one GET\n/transaction already returns for that transaction. A platform failure shows the\nplatform's own text. Any other failure shows that text only when it is marked\nsafe to display, and otherwise the generic sentence. atCap is true when those\ngroups cover the newest 1,000 errored transactions, the same cap as the Needs\nReview counts, so the counts are not the full set. Call this to explain a sync\nfailure without listing every errored transaction. Pass accountingStatus=errored\nto GET /transactions when the rows are needed. An organization with no sync\nfailures returns an empty groups list.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleAccountingSyncErrorsGet,
	HideHelpCommand: true,
}

func handleAccountingSyncErrorsGet(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Accounting.SyncErrors.Get(ctx, options...)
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
		Title:          "accounting:sync-errors get",
		Transform:      transform,
	})
}
