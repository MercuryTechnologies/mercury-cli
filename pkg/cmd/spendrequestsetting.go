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

var spendRequestsSettingsUpdate = cli.Command{
	Name:    "update",
	Usage:   "Turn Spend Requests on or off for the organization. Turning them off cancels\nevery pending Spend Request, so send the `confirmationVersion` from the latest\n`GET /spend/spend-requests/settings`; it is required when `enabled` is false.\nOnly an active Administrator of the organization can change the setting. The\ntoken needs the `spend_requests:manage` scope or Read and Write access. Missing\nor stale confirmation versions and blocked approvals change nothing, so a\ncorrected retry may reuse its `Idempotency-Key`. After a server error or\ntimeout, check the original request’s outcome before retrying because the change\nmay have committed.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[bool]{
			Name:     "enabled",
			Usage:    " Whether members can submit new Spend Requests. Turning this off cancels every pending Spend Request.",
			Required: true,
			BodyPath: "enabled",
		},
		&requestflag.Flag[*string]{
			Name:     "confirmation-version",
			Usage:    " Required when turning the setting off: the @confirmationVersion@ from reading the settings.",
			BodyPath: "confirmationVersion",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleSpendRequestsSettingsUpdate,
	HideHelpCommand: true,
}

var spendRequestsSettingsGet = cli.Command{
	Name:            "get",
	Usage:           "Read whether the organization accepts Spend Requests, how many are pending, and\nthe `confirmationVersion` to send when turning them off. Only an active\nAdministrator of the organization can read the setting. The token needs the\n`spend_requests:read` scope or Read access.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleSpendRequestsSettingsGet,
	HideHelpCommand: true,
}

func handleSpendRequestsSettingsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatRepeat,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := mercury.SpendRequestSettingUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Spend.Requests.Settings.Update(ctx, params, options...)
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
		Title:          "spend:requests:settings update",
		Transform:      transform,
	})
}

func handleSpendRequestsSettingsGet(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.Spend.Requests.Settings.Get(ctx, options...)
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
		Title:          "spend:requests:settings get",
		Transform:      transform,
	})
}
