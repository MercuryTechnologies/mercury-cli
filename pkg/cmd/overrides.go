package cmd

// overrides.go — Human-authored copy overrides for Stainless-generated commands.
//
// Stainless regenerates all other files in this package from the OpenAPI spec.
// This file is NOT generated and will survive codegen runs. It patches Usage
// strings (and global flag descriptions) to be concise, consistent, and free
// of HTTP implementation details, and reshapes the generated command tree.
//
// Keep cmd.go exactly as generated and make root command and flag changes
// here. stlc replays every edit to a generated file onto each regeneration,
// and an edit next to lines the generator changes stops the CLI build with a
// merge conflict.
//
// After a Stainless update, run `go build ./...` to confirm nothing broke.
// If Stainless renames a variable, the compiler will tell you here.

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"

	"github.com/MercuryTechnologies/mercury-cli/internal/apiquery"
	"github.com/MercuryTechnologies/mercury-cli/internal/requestflag"
	mercury "github.com/MercuryTechnologies/mercury-go"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

// resourcesCategory is the `mercury --help` heading for resource groups.
const resourcesCategory = "Resources"

// setFlagUsage overwrites the Usage text of a named flag on a command. It uses
// reflection so one helper works across all generic `requestflag.Flag[T]`
// instantiations without a per-type switch. Silently no-ops if the flag is
// missing (e.g. renamed by a Stainless update) — run `go build ./...` after
// codegen to catch any drift via the surrounding compile-checked references.
func setFlagUsage(cmd *cli.Command, name, usage string) {
	for _, f := range cmd.Flags {
		names := f.Names()
		if len(names) == 0 || names[0] != name {
			continue
		}
		v := reflect.ValueOf(f)
		if v.Kind() == reflect.Ptr {
			v = v.Elem()
		}
		u := v.FieldByName("Usage")
		if u.IsValid() && u.CanSet() && u.Kind() == reflect.String {
			u.SetString(usage)
		}
		return
	}
}

// groupUsage holds the help text for resource groups, keyed by their
// space-separated path under `mercury`. Top-level entries show in the
// `mercury --help` box.
var groupUsage = map[string]string{
	"accounting":                    "View accounting integration, fields, and sync status",
	"accounting classes":            "List accounting classes from your connected ERP",
	"accounting departments":        "List accounting departments from your connected ERP",
	"accounting gl-codes":           "List accounting GL codes from your connected ERP",
	"accounting integration":        "View connected accounting integration status",
	"accounting needs-review":       "View Needs Review transaction queue counts",
	"accounting sync-errors":        "View accounting sync failure counts by error",
	"accounting vendors":            "List accounting vendors from your connected ERP",
	"accounts":                      "List and view bank accounts",
	"auto-transfer-rules":           "List auto-transfer rules",
	"cards":                         "Issue, view, and manage debit and credit cards",
	"categories":                    "List expense categories",
	"credit":                        "List credit accounts",
	"customers":                     "Create, update, and manage customers",
	"events":                        "List and inspect API events",
	"invest":                        "List Invest accounts and their activity",
	"invoices":                      "Create, update, and manage invoices",
	"invoices attachments":          "Get accounts receivable attachment details",
	"invoices attachments products": "Create, list, and delete invoice products",
	"merchants":                     "List priority merchants for spend controls",
	"org":                           "View organization details",
	"payments":                      "Send money, request approvals, and transfer between accounts",
	"recipients":                    "Add, update, and manage payment recipients",
	"recipients attachments":        "List and upload recipient tax form attachments",
	"recipients invites":            "Create and manage recipient invites",
	"request-transfer":              "Request and view transfer approvals",
	"safes":                         "List and download SAFE agreements",
	"spend":                         "Manage budgets, receipts, reimbursements, and spend requests",
	"spend budgets":                 "Create, update, and manage budgets",
	"spend receipts":                "Upload receipts and match them to transactions",
	"spend reimbursements":          "Create, review, and track reimbursements",
	"spend requests":                "Create, review, and manage spend requests",
	"spend requests settings":       "View and toggle Spend Requests organization settings",
	"statements":                    "Download account statements as PDF",
	"statements accounts":           "List monthly account statements",
	"statements treasury":           "List treasury account statements",
	"transactions":                  "Search, update, and attach files to transactions",
	"transactions attachments":      "Upload and remove transaction file attachments",
	"treasury":                      "View treasury accounts and transactions",
	"users":                         "List and view organization team members",
	"webhooks":                      "Set up and manage webhook endpoints",
}

// nestColonGroups moves each top-level group named `a:b` (or `a:b:c`) under
// `a` as `b`, creating `a` when the generated code has no such group. Shallower
// names nest first, so `a:b:c` lands under the already-moved `a b`.
func nestColonGroups(root *cli.Command) {
	var colonGroups []*cli.Command
	topLevel := make([]*cli.Command, 0, len(root.Commands))
	for _, sub := range root.Commands {
		if strings.Contains(sub.Name, ":") {
			colonGroups = append(colonGroups, sub)
		} else {
			topLevel = append(topLevel, sub)
		}
	}
	root.Commands = topLevel
	slices.SortStableFunc(colonGroups, func(a, b *cli.Command) int {
		return cmp.Compare(strings.Count(a.Name, ":"), strings.Count(b.Name, ":"))
	})

	for _, group := range colonGroups {
		segments := strings.Split(group.Name, ":")
		parents, leaf := segments[:len(segments)-1], segments[len(segments)-1]
		parent := root
		for i, segment := range parents {
			next := parent.Command(segment)
			if next == nil {
				next = &cli.Command{
					Name:    segment,
					Usage:   groupUsage[strings.Join(segments[:i+1], " ")],
					Suggest: true,
				}
				if parent == root {
					next.Category = resourcesCategory
				}
				parent.Commands = append(parent.Commands, next)
			}
			parent = next
		}
		group.Name = leaf
		group.Category = ""
		if usage, ok := groupUsage[strings.Join(segments, " ")]; ok {
			group.Usage = usage
		}
		parent.Commands = append(parent.Commands, group)
	}
}

func init() {
	// ── Commands that are not generated ──────────────────────────────────────
	Command.Commands = append(Command.Commands,
		&authLogin,
		&authLogout,
		&authStatus,
		&upgrade,
		&cli.Command{
			Name:     "hat",
			Usage:    "The most important command",
			Category: resourcesCategory,
			Action:   openHat,
		},
	)

	// ── Flatten `onboarding apply` to a top-level `mercury apply` command ─────
	//
	// Stainless generates the apply method nested under an `onboarding` resource
	// wrapper (i.e. `mercury onboarding apply`). We hoist it to the top level so
	// the CLI exposes `mercury apply` directly, dropping the wrapper. The
	// generated onboarding_test.go only references onboardingApply for compile
	// checks (its mock-server runs are t.Skip-ed), so removing the wrapper is safe.
	onboardingApply.Usage = "Get started applying to Mercury"
	onboardingApply.Category = "Onboarding"
	flattened := make([]*cli.Command, 0, len(Command.Commands))
	for _, sub := range Command.Commands {
		if sub.Name == "onboarding" {
			continue
		}
		flattened = append(flattened, sub)
	}
	Command.Commands = append(flattened, &onboardingApply)

	// ── Nest `parent:child` resource groups ──────────────────────────────────
	//
	// Stainless generates nested resources as flat top-level groups such as
	// `spend:receipts`. nestColonGroups moves them under their parent, so the
	// CLI exposes `mercury spend receipts`.
	nestColonGroups(Command)

	// ── Top-level resource groups ────────────────────────────────────────────
	//
	// These match by string name because the resource groups are declared inline
	// in cmd.go, not as named package-level vars. If Stainless renames a resource,
	// the group keeps its generated (empty) description with no compiler error.
	// Groups the generator adds later land under resourcesCategory without an edit.
	for _, sub := range Command.Commands {
		if sub.Category != "API RESOURCE" {
			continue
		}
		sub.Category = resourcesCategory
		if usage, ok := groupUsage[sub.Name]; ok {
			sub.Usage = usage
		}
	}

	// ── Global flag overrides ────────────────────────────────────────────────
	debug := slices.IndexFunc(Command.Flags, func(f cli.Flag) bool { return f.Names()[0] == "debug" })
	Command.Flags = slices.Insert(Command.Flags, debug+1, cli.Flag(&cli.BoolFlag{
		Name:    "yes",
		Aliases: []string{"y"},
		Usage:   "Skip confirmation prompts",
	}))
	for _, f := range Command.Flags {
		switch f.Names()[0] {
		case "environment":
			if sf, ok := f.(*cli.StringFlag); ok {
				sf.Usage = "API environment: sandbox or production"
				sf.Validator = func(environment string) error {
					return ValidateEnvironment(environment, "--environment")
				}
			}
		case "api-key":
			if rf, ok := f.(*requestflag.Flag[string]); ok {
				rf.Usage = "Mercury API token (from dashboard settings)"
			}
		case "format":
			if sf, ok := f.(*cli.StringFlag); ok {
				sf.Usage = "Output format (auto|json|jsonl|pretty|raw|yaml|csv|explore)"
			}
		case "format-error":
			if sf, ok := f.(*cli.StringFlag); ok {
				sf.Usage = "Error format (auto|json|jsonl|pretty|raw|yaml|csv|explore)"
			}
		case "transform":
			if sf, ok := f.(*cli.StringFlag); ok {
				sf.Usage = "Transform output with a GJSON expression"
			}
		case "transform-error":
			if sf, ok := f.(*cli.StringFlag); ok {
				sf.Usage = "Transform error output with a GJSON expression"
			}
		case "raw-output":
			if bf, ok := f.(*cli.BoolFlag); ok {
				bf.Usage = "If the result is a string, print it without JSON quotes."
			}
		}
	}

	// ── Subcommand description overrides ─────────────────────────────────────
	//
	// Principles applied:
	//   - Keep first line under ~60 chars (avoids wrapping in the help box)
	//   - Imperative voice: "List", "Get", "Create" (not "Retrieve a paginated...")
	//   - No HTTP internals (Content-Disposition, multipart/form-data)
	//   - "(supports pagination)" as standard suffix for list commands
	//   - Keep genuinely useful warnings ("This action cannot be undone.")

	// accounts
	accountsList.Usage = "List all accounts in your organization (supports pagination)"
	accountsGet.Usage = "Get an account by ID"

	// cards
	cardsList.Usage = "List debit and credit cards (supports pagination)"

	// categories
	categoriesList.Usage = "List expense categories (supports pagination)"

	// credit
	creditList.Usage = "List credit accounts for your organization"

	// customers
	customersList.Usage = "List customers (supports pagination)"
	customersGet.Usage = "Get a customer by ID"

	// events
	eventsList.Usage = "List API events (supports pagination)"
	eventsGet.Usage = "Get an API event by ID"

	// invoices
	invoicesList.Usage = "List invoices (supports pagination)"
	invoicesDownload.Usage = "Download an invoice as PDF"
	invoicesGet.Usage = "Get an invoice by ID"

	// invoice attachments
	invoicesAttachmentsList.Usage = "List attachments for an invoice"
	invoicesAttachmentsGet.Usage = "Get attachment details including download URL"

	// org
	orgGet.Usage = "View your organization details"

	// payments
	paymentsCreate.Usage = "Send money from an account to a recipient"
	paymentsList.Usage = "List payment approval requests (supports pagination)"
	paymentsGet.Usage = "Get a payment approval request by ID"
	paymentsRequest.Usage = "Request approval to send money"
	paymentsTransfer.Usage = "Transfer funds between accounts in your organization"

	// payments create flags
	setFlagUsage(&paymentsCreate, "account-id", "Account to send from")
	setFlagUsage(&paymentsCreate, "recipient-id", "Recipient to pay (use 'recipients list' to find)")
	setFlagUsage(&paymentsCreate, "amount", "Amount in dollars, e.g. 5000.00")
	setFlagUsage(&paymentsCreate, "payment-method", "One of: ach, check, domesticWire, internationalWire")
	setFlagUsage(&paymentsCreate, "idempotency-key", "Unique key to prevent duplicate payments")
	setFlagUsage(&paymentsCreate, "external-memo", "Memo visible to the recipient")
	setFlagUsage(&paymentsCreate, "note", "Internal note (visible to your team only)")
	setFlagUsage(&paymentsCreate, "purpose", "Wire transfer purpose (required for domesticWire)")

	// payments request flags
	setFlagUsage(&paymentsRequest, "account-id", "Account to send from")
	setFlagUsage(&paymentsRequest, "recipient-id", "Recipient to pay (use 'recipients list' to find)")
	setFlagUsage(&paymentsRequest, "amount", "Amount in dollars, e.g. 5000.00")
	setFlagUsage(&paymentsRequest, "idempotency-key", "Unique key to prevent duplicate payments")
	setFlagUsage(&paymentsRequest, "external-memo", "Memo visible to the recipient")
	setFlagUsage(&paymentsRequest, "note", "Internal note (visible to your team only)")

	// payments transfer flags
	setFlagUsage(&paymentsTransfer, "source-account-id", "Account to transfer from")
	setFlagUsage(&paymentsTransfer, "destination-account-id", "Account to transfer to")
	setFlagUsage(&paymentsTransfer, "amount", "Amount in dollars, e.g. 5000.00")
	setFlagUsage(&paymentsTransfer, "idempotency-key", "Unique key to prevent duplicate transfers")
	setFlagUsage(&paymentsTransfer, "note", "Internal note")

	// payments list flags
	setFlagUsage(&paymentsList, "account-id", "Filter by account")
	setFlagUsage(&paymentsList, "end-before", "Paginate backwards from this request ID")
	setFlagUsage(&paymentsList, "start-after", "Paginate forwards from this request ID")
	setFlagUsage(&paymentsList, "status", "Filter by status (pendingApproval, approved, rejected, cancelled)")

	// recipients
	recipientsList.Usage = "List payment recipients (supports pagination)"
	recipientsGet.Usage = "Get a recipient by ID"

	// recipient attachments
	recipientsAttachmentsList.Usage = "List recipient tax form attachments (supports pagination)"
	recipientsAttachmentsAttach.Usage = "Upload a tax form attachment for a recipient"

	// safes
	safesList.Usage = "List SAFE agreements for your organization"
	safesDownload.Usage = "Download a SAFE agreement as PDF"
	safesGet.Usage = "Get a SAFE agreement by ID"

	// spend requests
	spendRequestsCreate.Usage = "Submit a new spend request"
	setFlagUsage(&spendRequestsCreate, "amount", "Dollar amount (limit requests: new total limit for cardLimit-funded cards, or additional allocation for budgets-funded cards)")
	spendRequestsUpdate.Usage = "Update a pending spend request"
	spendRequestsUpdate.Description = "Only pending requests can be edited. For card requests, resend --amount to keep the requested spending limit; omitting --amount or sending null clears it. For limit requests, --amount is required."
	setFlagUsage(&spendRequestsUpdate, "amount", "Dollar amount (card requests: omitting or null clears the stored limit; limit requests: required, new total for cardLimit-funded cards or additional allocation for budgets-funded cards)")
	spendRequestsList.Usage = "List spend requests (supports pagination)"
	spendRequestsCancel.Usage = "Cancel a pending spend request"
	spendRequestsDeny.Usage = "Deny a pending spend request"
	spendRequestsGet.Usage = "Get a spend request by ID"

	// spend requests settings
	spendRequestsSettingsGet.Usage = "View Spend Requests organization settings"
	spendRequestsSettingsUpdate.Usage = "Turn Spend Requests on or off for your organization"
	spendRequestsSettingsUpdate.Description = "Turning Spend Requests off cancels every pending Spend Request and emails every active admin. Requires --confirmation-version from 'mercury spend requests settings get'. Prompts for confirmation when disabling unless --yes is set."
	setFlagUsage(&spendRequestsSettingsUpdate, "enabled", "Whether members can submit new Spend Requests (false cancels all pending requests)")
	setFlagUsage(&spendRequestsSettingsUpdate, "confirmation-version", "Required when turning off; get from 'mercury spend requests settings get'")
	spendRequestsSettingsUpdate.Action = handleSpendRequestsSettingsUpdateWithConfirm

	// statements
	statementsDownload.Usage = "Download an account statement as PDF"
	statementsAccountsList.Usage = "List monthly statements for an account (supports pagination)"
	statementsTreasuryList.Usage = "List statements for a treasury account (supports pagination)"

	// transactions
	transactionsUpdate.Usage = "Update a transaction's note or category"
	transactionsList.Usage = "List transactions across all accounts (supports pagination)"
	transactionsGet.Usage = "Get a transaction by ID"

	// transaction attachments
	transactionsAttachmentsAttach.Usage = "Upload a file attachment to a transaction"
	transactionsAttachmentsDetach.Usage = "Remove a receipt attachment from a transaction"
	transactionsAttachmentsDetach.Description = "Only the attachment owner can remove it. Removing the last qualifying receipt rechecks the receipt requirement and can reopen a receipt task; reattaching requires a fresh upload. Prompts for confirmation unless --yes is set."
	transactionsAttachmentsDetach.Action = handleTransactionsAttachmentsDetachWithConfirm

	// treasury
	treasuryList.Usage = "List treasury accounts (supports pagination)"
	treasuryTransactions.Usage = "List transactions for a treasury account (supports pagination)"

	// users
	usersList.Usage = "List organization team members (supports pagination)"
	usersGet.Usage = "Get a team member by ID"

	// onboarding
	// The server defaults omitted client to "mcp", so default it to "cli".
	for _, f := range onboardingApply.Flags {
		if rf, ok := f.(*requestflag.Flag[string]); ok && rf.Name == "client" {
			rf.Hidden = true
			rf.Const = true
			rf.Default = "cli"
		}
	}

	// onboarding apply: --template prints a blank apply.yaml and exits (no API call).
	onboardingApply.Flags = append(onboardingApply.Flags,
		&cli.BoolFlag{Name: "template", Usage: "Print a blank annotated apply.yaml template and exit"})

	// onboarding apply flags
	setFlagUsage(&onboardingApply, "application-kind", "Application type: businessBanking or formation")
	setFlagUsage(&onboardingApply, "onboarding-data", "Onboarding payload (company info, owners, addresses, formation details)")

	// Override onboarding apply to display the signup link prominently.
	onboardingApply.Action = onboardingApplyOverride

	// webhooks
	webhooksList.Usage = "List webhook endpoints (supports pagination)"
	webhooksGet.Usage = "Get a webhook endpoint by ID"
	webhooksVerify.Usage = "Send a test event to verify a webhook endpoint"
	webhooksUpdate.Usage = "Update a webhook endpoint's configuration"
}

func onboardingApplyOverride(ctx context.Context, cmd *cli.Command) error {
	if cmd.Bool("template") {
		fmt.Fprint(os.Stdout, applyTemplate)
		return nil
	}

	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	if len(cmd.Args().Slice()) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", cmd.Args().Slice())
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

	params := mercury.OnboardingApplyParams{}
	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Onboarding.Apply(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	if link := obj.Get("signupLink"); link.Exists() {
		fmt.Fprintf(os.Stdout, "\n  Open this link to continue your Mercury application:\n\n")
		fmt.Fprintf(os.Stdout, "  \033[1;4m%s\033[0m\n\n", link.String())
		return nil
	}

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

func handleTransactionsAttachmentsDetachWithConfirm(ctx context.Context, cmd *cli.Command) error {
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("attachment-id") && len(unusedArgs) > 0 {
		if err := cmd.Set("attachment-id", unusedArgs[0]); err != nil {
			return err
		}
		unusedArgs = unusedArgs[1:]
	}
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

	transactionID := cmd.Value("transaction-id").(string)
	attachmentID := cmd.Value("attachment-id").(string)
	if strings.TrimSpace(transactionID) == "" {
		return fmt.Errorf("missing required transaction-id parameter")
	}
	if strings.TrimSpace(attachmentID) == "" {
		return fmt.Errorf("missing required attachment-id parameter")
	}

	details := []ConfirmDetail{
		{Label: "Transaction", Value: transactionID},
		{Label: "Attachment", Value: attachmentID},
		{Label: "Warning", Value: "Removing the last qualifying receipt can reopen a receipt requirement task. Reattaching requires a fresh upload."},
	}
	if err := confirmAction(cmd, "Remove Transaction Receipt", details); err != nil {
		return err
	}

	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	params := mercury.TransactionAttachmentDetachParams{
		TransactionID: transactionID,
	}

	return client.Transactions.Attachments.Detach(
		ctx,
		attachmentID,
		params,
		options...,
	)
}

func handleSpendRequestsSettingsUpdateWithConfirm(ctx context.Context, cmd *cli.Command) error {
	unusedArgs := cmd.Args().Slice()
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	var body any
	options, err := flagOptionsWithBody(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatRepeat,
		ApplicationJSON,
		false,
		&body,
	)
	if err != nil {
		return err
	}

	bodyMap, _ := body.(map[string]any)
	enabling, _ := bodyMap["enabled"].(bool)
	if !enabling {
		details := []ConfirmDetail{
			{Label: "Setting", Value: "Spend Requests -> OFF"},
			{Label: "Warning", Value: "Cancels all pending spend requests and emails every active admin."},
		}
		switch cv := bodyMap["confirmationVersion"].(type) {
		case string:
			if cv != "" {
				details = append(details, ConfirmDetail{Label: "Confirmation Version", Value: cv})
			}
		case *string:
			if cv != nil && *cv != "" {
				details = append(details, ConfirmDetail{Label: "Confirmation Version", Value: *cv})
			}
		}
		if err := confirmAction(cmd, "Turn Off Spend Requests", details); err != nil {
			return err
		}
	}

	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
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
