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

var onboardingApply = requestflag.WithInnerFlags(cli.Command{
	Name:    "apply",
	Usage:   "Submit onboarding data to prefill a Mercury business banking or formation\napplication, and get back a signup link for the applicant. Needs no API key. The\npartner is set by the server. Accepts the same onboarding data as the partner\nAPI, including documents; no invite email is sent. For both `businessBanking`\nand `formation`, supplied answers to questions in the\n`GET /onboarding/questions` catalogue must satisfy its `answerSchema` for the\nsame `applicationKind`, or the request is rejected with 400\n`invalid_onboarding_data`; the exception is that for `businessBanking`,\n`onboardingData.formationDetails.federalEin` also accepts `Pending` and null.\n`applicationKind` alone selects the application:\n`onboardingData.applicationType` `FormationApplication` is rejected even though\nthe shared schema lists it. A business banking application ignores\n`founderVesting` and `beneficialOwners[].vestingStartDate` and does not store\nthem; a malformed value is still rejected.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "application-kind",
			Usage:    `Allowed values: "businessBanking", "formation".`,
			Required: true,
			BodyPath: "applicationKind",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "onboarding-data",
			Required: true,
			BodyPath: "onboardingData",
		},
		&requestflag.Flag[string]{
			Name:     "client",
			Usage:    `Allowed values: "mcp", "cli".`,
			BodyPath: "client",
		},
	},
	Action:          handleOnboardingApply,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"onboarding-data": {
		&requestflag.InnerFlag[[]map[string]any]{
			Name:       "onboarding-data.beneficial-owners",
			InnerField: "beneficialOwners",
		},
		&requestflag.InnerFlag[string]{
			Name:       "onboarding-data.partner",
			InnerField: "partner",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "onboarding-data.about",
			InnerField: "about",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "onboarding-data.application-type",
			Usage:      `Allowed values: "PendingEINApplication", "DefaultApplication", "FormationApplication".`,
			InnerField: "applicationType",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "onboarding-data.business-contact-details",
			InnerField: "businessContactDetails",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "onboarding-data.business-legal-address",
			InnerField: "businessLegalAddress",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "onboarding-data.business-physical-address",
			InnerField: "businessPhysicalAddress",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "onboarding-data.formation-details",
			InnerField: "formationDetails",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "onboarding-data.founder-vesting",
			Usage:      " The founders' vesting schedule, for a formation application. An omitted\n field keeps Mercury's standard terms. Other applications ignore valid values\n and don't store them; invalid values are still rejected.",
			InnerField: "founderVesting",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "onboarding-data.invite-email",
			InnerField: "inviteEmail",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "onboarding-data.webhook-url",
			InnerField: "webhookURL",
		},
	},
})

func handleOnboardingApply(ctx context.Context, cmd *cli.Command) error {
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

	params := mercury.OnboardingApplyParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Onboarding.Apply(ctx, params, options...)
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
		Title:          "onboarding apply",
		Transform:      transform,
	})
}
