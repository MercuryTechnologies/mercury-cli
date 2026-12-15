// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/MercuryTechnologies/mercury-cli/internal/apiquery"
	"github.com/MercuryTechnologies/mercury-cli/internal/requestflag"
	"github.com/MercuryTechnologies/mercury-go"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var accountingNeedsReviewGet = cli.Command{
	Name:    "get",
	Usage:   "Return how many transactions are in each Needs Review group on the Accounting\npage, with the same groups and the same 1,000-row cap as that page.\nreadyToApprove is coded by the similarity checker or set by hand, and is\nblocker-free. needsReview is blocker-free but coded by a user rule or AI, or is\nnot eligible to mark ready. missingCoding is missing a GL code or a required\nvendor or customer. missingReceiptOrNote is fully coded, but a spend policy\nstill requires a receipt or note. unmappedAccountTransactions counts Needs\nReview rows on a Mercury account with no GL account mapping. Mapping the account\nfixes those rows, not coding each one. atCap is true when the four groups hit\nthe cap. Optional start and end filter on posted time, which is created time\nuntil a transaction posts. GET /transactions filters start and end on created\ntime, so a reviewGroup list with dates can differ from these counts. Pass one\ngroup to GET /transactions as reviewGroup to list its rows. Call this for the\nqueue counts, not for the rows. Returns zeros when the organization uses Mercury\nBooks.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "end",
			Usage:     "YYYY-MM-DD. Filters on posted time, which is created time until a transaction posts. Must be on or after start when both are set. GET /transactions filters end on created time, so the same date can return a different set there.",
			QueryPath: "end",
		},
		&requestflag.Flag[string]{
			Name:      "start",
			Usage:     "YYYY-MM-DD. Filters on posted time, which is created time until a transaction posts. GET /transactions filters start on created time, so the same date can return a different set there.",
			QueryPath: "start",
		},
	},
	Action:          handleAccountingNeedsReviewGet,
	HideHelpCommand: true,
}

func handleAccountingNeedsReviewGet(ctx context.Context, cmd *cli.Command) error {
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

	params := mercury.AccountingNeedsReviewGetParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Accounting.NeedsReview.Get(ctx, params, options...)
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
		Title:          "accounting:needs-review get",
		Transform:      transform,
	})
}
