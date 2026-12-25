// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/MercuryTechnologies/mercury-cli/internal/autocomplete"
	"github.com/MercuryTechnologies/mercury-cli/internal/requestflag"
	docs "github.com/urfave/cli-docs/v3"
	"github.com/urfave/cli/v3"
)

var (
	Command            *cli.Command
	CommandErrorBuffer bytes.Buffer
)

func init() {
	Command = &cli.Command{
		Name:      "mercury",
		Usage:     "CLI for the mercury API",
		Suggest:   true,
		Version:   Version,
		ErrWriter: &CommandErrorBuffer,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "debug",
				Usage: "Enable debug logging",
			},
			&cli.StringFlag{
				Name:        "base-url",
				DefaultText: "url",
				Usage:       "Override the base URL for API requests",
				Validator: func(baseURL string) error {
					return ValidateBaseURL(baseURL, "--base-url")
				},
			},
			&cli.StringFlag{
				Name:  "format",
				Usage: "The format for displaying response data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "format-error",
				Usage: "The format for displaying error data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "transform",
				Usage: "The GJSON transformation for data output.",
			},
			&cli.StringFlag{
				Name:  "transform-error",
				Usage: "The GJSON transformation for errors.",
			},
			&cli.BoolFlag{
				Name:    "raw-output",
				Aliases: []string{"r"},
				Usage:   "If the result is a string, print it without JSON quotes. This can be useful for making output transforms talk to non-JSON-based systems.",
			},
			&requestflag.Flag[string]{
				Name:    "api-key",
				Usage:   "Bearer token authentication for Mercury API.\n\nUse your API token in the Authorization header:\n`Authorization: Bearer TOKEN`\n\nExample:\n`Authorization: Bearer secret-token:mercury_<TOKEN>`\n\nYour Mercury API token should include the 'secret-token:' prefix.\nTokens can be generated from your Mercury dashboard settings.\n",
				Sources: cli.EnvVars("MERCURY_API_KEY"),
			},
			&cli.StringFlag{
				Name:  "environment",
				Usage: "Set the environment for API requests",
			},
		},
		Commands: []*cli.Command{
			{
				Name:     "customers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&customersCreate,
					&customersUpdate,
					&customersList,
					&customersDelete,
					&customersGet,
				},
			},
			{
				Name:     "invoices",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&invoicesCreate,
					&invoicesUpdate,
					&invoicesList,
					&invoicesCancel,
					&invoicesDownload,
					&invoicesGet,
					&invoicesRetrievePayments,
				},
			},
			{
				Name:     "invoices:attachments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&invoicesAttachmentsList,
					&invoicesAttachmentsGet,
				},
			},
			{
				Name:     "invoices:attachments:products",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&invoicesAttachmentsProductsCreate,
					&invoicesAttachmentsProductsList,
					&invoicesAttachmentsProductsDelete,
				},
			},
			{
				Name:     "cards",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&cardsCreate,
					&cardsUpdate,
					&cardsList,
					&cardsCancel,
					&cardsFreeze,
					&cardsGet,
					&cardsReveal,
					&cardsUnfreeze,
				},
			},
			{
				Name:     "categories",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&categoriesCreate,
					&categoriesUpdate,
					&categoriesList,
					&categoriesDelete,
				},
			},
			{
				Name:     "credit",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&creditList,
					&creditRetrieveStatements,
				},
			},
			{
				Name:     "events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&eventsList,
					&eventsGet,
				},
			},
			{
				Name:     "org",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&orgGet,
				},
			},
			{
				Name:     "payments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&paymentsCreate,
					&paymentsList,
					&paymentsGet,
					&paymentsRequest,
					&paymentsRetrieveTransactions,
					&paymentsTransfer,
				},
			},
			{
				Name:     "safes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&safesList,
					&safesDownload,
					&safesGet,
				},
			},
			{
				Name:     "spend:budgets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&spendBudgetsCreate,
					&spendBudgetsUpdate,
					&spendBudgetsList,
					&spendBudgetsArchive,
					&spendBudgetsAssignTransaction,
					&spendBudgetsGet,
					&spendBudgetsListExpenditures,
					&spendBudgetsListMembers,
				},
			},
			{
				Name:     "spend:receipts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&spendReceiptsList,
					&spendReceiptsCreateUploadURL,
					&spendReceiptsGet,
					&spendReceiptsMatch,
				},
			},
			{
				Name:     "spend:reimbursements",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&spendReimbursementsCreate,
					&spendReimbursementsUpdate,
					&spendReimbursementsList,
					&spendReimbursementsApprove,
					&spendReimbursementsCancel,
					&spendReimbursementsDeny,
					&spendReimbursementsGet,
					&spendReimbursementsMarkPaid,
					&spendReimbursementsUnmarkPaid,
				},
			},
			{
				Name:     "spend:requests",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&spendRequestsCreate,
					&spendRequestsUpdate,
					&spendRequestsList,
					&spendRequestsCancel,
					&spendRequestsDeny,
					&spendRequestsGet,
				},
			},
			{
				Name:     "spend:requests:settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&spendRequestsSettingsUpdate,
					&spendRequestsSettingsGet,
				},
			},
			{
				Name:     "statements",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&statementsDownload,
				},
			},
			{
				Name:     "statements:accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&statementsAccountsList,
				},
			},
			{
				Name:     "statements:treasury",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&statementsTreasuryList,
				},
			},
			{
				Name:     "treasury",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&treasuryList,
					&treasuryTransactions,
				},
			},
			{
				Name:     "users",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&usersCreate,
					&usersUpdate,
					&usersList,
					&usersDelete,
					&usersGet,
				},
			},
			{
				Name:     "webhooks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webhooksCreate,
					&webhooksUpdate,
					&webhooksList,
					&webhooksDelete,
					&webhooksGet,
					&webhooksVerify,
				},
			},
			{
				Name:     "accounting:gl-codes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountingGlCodesList,
				},
			},
			{
				Name:     "accounting:classes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountingClassesList,
				},
			},
			{
				Name:     "accounting:departments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountingDepartmentsList,
				},
			},
			{
				Name:     "accounting:vendors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountingVendorsList,
				},
			},
			{
				Name:     "accounting:integration",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountingIntegrationGet,
				},
			},
			{
				Name:     "accounting:needs-review",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountingNeedsReviewGet,
				},
			},
			{
				Name:     "accounting:sync-errors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountingSyncErrorsGet,
				},
			},
			{
				Name:     "accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accountsList,
					&accountsGet,
					&accountsGetTransaction,
					&accountsRetrieveCards,
				},
			},
			{
				Name:     "recipients",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&recipientsCreate,
					&recipientsUpdate,
					&recipientsList,
					&recipientsDelete,
					&recipientsGet,
				},
			},
			{
				Name:     "recipients:attachments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&recipientsAttachmentsList,
					&recipientsAttachmentsAttach,
				},
			},
			{
				Name:     "recipients:invites",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&recipientsInvitesCreate,
					&recipientsInvitesList,
					&recipientsInvitesDelete,
					&recipientsInvitesGet,
				},
			},
			{
				Name:     "transactions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&transactionsUpdate,
					&transactionsList,
					&transactionsGet,
				},
			},
			{
				Name:     "transactions:attachments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&transactionsAttachmentsAttach,
					&transactionsAttachmentsDetach,
				},
			},
			{
				Name:     "onboarding",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&onboardingApply,
				},
			},
			{
				Name:     "auto-transfer-rules",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&autoTransferRulesRetrieveAutoTransferRules,
				},
			},
			{
				Name:     "invest",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&investList,
					&investRetrieveActivity,
				},
			},
			{
				Name:     "merchants",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&merchantsList,
				},
			},
			{
				Name:     "request-transfer",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&requestTransferRetrieve,
					&requestTransferRequestTransfer,
					&requestTransferRetrieveRequestTransfer,
				},
			},
			{
				Name:            "@manpages",
				Usage:           "Generate documentation for 'man'",
				UsageText:       "mercury @manpages [-o mercury.1] [--gzip]",
				Hidden:          true,
				Action:          generateManpages,
				HideHelpCommand: true,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "write manpages to the given folder",
						Value:   "man",
					},
					&cli.BoolFlag{
						Name:    "gzip",
						Aliases: []string{"z"},
						Usage:   "output gzipped manpage files to .gz",
						Value:   true,
					},
					&cli.BoolFlag{
						Name:    "text",
						Aliases: []string{"z"},
						Usage:   "output uncompressed text files",
						Value:   false,
					},
				},
			},
			{
				Name:            "__complete",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.ExecuteShellCompletion,
			},
			{
				Name:            "@completion",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.OutputCompletionScript,
			},
		},
		HideHelpCommand: true,
	}
}

func generateManpages(ctx context.Context, c *cli.Command) error {
	manpage, err := docs.ToManWithSection(Command, 1)
	if err != nil {
		return err
	}
	dir := c.String("output")
	err = os.MkdirAll(filepath.Join(dir, "man1"), 0755)
	if err != nil {
		// handle error
	}
	if c.Bool("text") {
		file, err := os.Create(filepath.Join(dir, "man1", "mercury.1"))
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := file.WriteString(manpage); err != nil {
			return err
		}
	}
	if c.Bool("gzip") {
		file, err := os.Create(filepath.Join(dir, "man1", "mercury.1.gz"))
		if err != nil {
			return err
		}
		defer file.Close()
		gzWriter := gzip.NewWriter(file)
		defer gzWriter.Close()
		_, err = gzWriter.Write([]byte(manpage))
		if err != nil {
			return err
		}
	}
	fmt.Printf("Wrote manpages to %s\n", dir)
	return nil
}
