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

var spendRequestsCreate = cli.Command{
	Name:    "create",
	Usage:   "Submit a new spend request as the token's user: either a new card request\n(`type: \"card\"`) or a limit increase request on an existing open card owned by\nthe requester (`type: \"limit\"`). For limit requests, `amount` is the requested\nnew total spending limit on `cardLimit`-funded cards, or the requested\nadditional budget allocation increase on `budgets`-funded cards. Returns the new\nspend request id.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "memo",
			Usage:    " Non-empty reason for the spend request (at most 140 characters).",
			Required: true,
			BodyPath: "memo",
		},
		&requestflag.Flag[string]{
			Name:     "type",
			Usage:    "Kind of spend request: `card` (request a new card) or `limit` (increase limit on an existing card).",
			Required: true,
			BodyPath: "type",
		},
		&requestflag.Flag[*float64]{
			Name:     "amount",
			Usage:    "A dollar amount",
			BodyPath: "amount",
		},
		&requestflag.Flag[*string]{
			Name:     "card-id",
			Usage:    " Existing open card owned by the requester. Required for @limit@ requests; omitted for @card@ requests.",
			BodyPath: "cardId",
		},
		&requestflag.Flag[*string]{
			Name:     "card-kind",
			Usage:    `Allowed values: "debit", "credit".`,
			BodyPath: "cardKind",
		},
		&requestflag.Flag[*string]{
			Name:     "card-realm",
			Usage:    " Optional card realm for @card@ requests; defaults to @virtual@.",
			BodyPath: "cardRealm",
		},
		&requestflag.Flag[*string]{
			Name:     "duration",
			Usage:    `Allowed values: "permanent", "temporary".`,
			BodyPath: "duration",
		},
		&requestflag.Flag[any]{
			Name:     "expiration-date",
			Usage:    " Optional end date for temporary limit requests or one-time card requests.",
			BodyPath: "expirationDate",
		},
		&requestflag.Flag[*string]{
			Name:     "limit-period",
			Usage:    `Allowed values: "daily", "weekly", "monthly", "yearly".`,
			BodyPath: "limitPeriod",
		},
		&requestflag.Flag[*string]{
			Name:     "nickname",
			Usage:    " Optional nickname for @card@ requests.",
			BodyPath: "nickname",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleSpendRequestsCreate,
	HideHelpCommand: true,
}

var spendRequestsUpdate = cli.Command{
	Name:    "update",
	Usage:   "Update the mutable fields of a pending spend request. Only pending requests can\nbe edited. Omitting `duration` keeps the stored duration. For card requests,\nresend `amount` to keep the requested spending limit; omitting `amount` or\nsending `null` clears the stored limit. For limit requests, `amount` is required\nand is the requested new total spending limit on `cardLimit`-funded cards or the\nrequested additional budget allocation increase on `budgets`-funded cards.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "spend-request-id",
			Required:  true,
			PathParam: "spendRequestId",
		},
		&requestflag.Flag[string]{
			Name:     "memo",
			Usage:    " Updated non-empty reason (at most 140 characters).",
			Required: true,
			BodyPath: "memo",
		},
		&requestflag.Flag[*float64]{
			Name:     "amount",
			Usage:    "A dollar amount",
			BodyPath: "amount",
		},
		&requestflag.Flag[*bool]{
			Name:     "clear-expiration-date",
			Usage:    " When true, clears a previously set expiration date on a temporary limit request. Cannot be\n combined with @expirationDate@.",
			BodyPath: "clearExpirationDate",
		},
		&requestflag.Flag[*string]{
			Name:     "duration",
			Usage:    `Allowed values: "permanent", "temporary".`,
			BodyPath: "duration",
		},
		&requestflag.Flag[any]{
			Name:     "expiration-date",
			Usage:    " Updated expiration date. Cannot be combined with @clearExpirationDate: true@.",
			BodyPath: "expirationDate",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleSpendRequestsUpdate,
	HideHelpCommand: true,
}

var spendRequestsList = cli.Command{
	Name:    "list",
	Usage:   "Retrieve a paginated list of spend requests (card requests and spend limit\nincrease requests) for the organization. Reviewers with card management access\nsee all card requests and limit requests on accounts they can access; other\nmembers see only their own requests. Filter by status, type (`card` or `limit`),\nrequesterId, or cardId. Supports cursor-based pagination with limit, order,\nstart_at, start_after, and end_before query parameters.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "card-id",
			Usage:     "Unique identifier for a card",
			QueryPath: "cardId",
		},
		&requestflag.Flag[string]{
			Name:      "end-before",
			Usage:     "The ID of the spend request to end the page before (exclusive). When provided, results will end just before this ID and work backwards. Use this for reverse pagination or to retrieve previous pages. Cannot be combined with start_after.",
			QueryPath: "end_before",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of results to return. Allowed range: 1 to 1000. Defaults to 1000",
			Default:   1000,
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "order",
			Usage:     "Sort order. Can be 'asc' or 'desc'. Defaults to 'asc'",
			Default:   "asc",
			QueryPath: "order",
		},
		&requestflag.Flag[string]{
			Name:      "requester-id",
			Usage:     "ID for the user",
			QueryPath: "requesterId",
		},
		&requestflag.Flag[string]{
			Name:      "start-after",
			Usage:     "The ID of the spend request to start the page after (exclusive). When provided, results will begin with the spend request immediately following this ID. Use this for standard forward pagination to get the next page of results. Cannot be combined with end_before.",
			QueryPath: "start_after",
		},
		&requestflag.Flag[string]{
			Name:      "start-at",
			Usage:     "The ID of the spend request to start the page at (inclusive). Cannot be combined with start_after or end_before.",
			QueryPath: "start_at",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     `Allowed values: "pending", "approved", "denied", "cancelled", "expired".`,
			QueryPath: "status",
		},
		&requestflag.Flag[string]{
			Name:      "type",
			Usage:     `Allowed values: "card", "limit".`,
			QueryPath: "type",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleSpendRequestsList,
	HideHelpCommand: true,
}

var spendRequestsCancel = cli.Command{
	Name:    "cancel",
	Usage:   "Cancel a pending spend request as its requester. Only pending requests can be\ncancelled.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "spend-request-id",
			Required:  true,
			PathParam: "spendRequestId",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleSpendRequestsCancel,
	HideHelpCommand: true,
}

var spendRequestsDeny = cli.Command{
	Name:    "deny",
	Usage:   "Deny a pending spend request on behalf of the organization. Requires card\nmanagement permissions and access to the card's funding account for limit\nrequests.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "spend-request-id",
			Required:  true,
			PathParam: "spendRequestId",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleSpendRequestsDeny,
	HideHelpCommand: true,
}

var spendRequestsGet = cli.Command{
	Name:    "get",
	Usage:   "Retrieve details of a specific spend request (card request or limit increase\nrequest) by its id.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "spend-request-id",
			Required:  true,
			PathParam: "spendRequestId",
		},
	},
	Action:          handleSpendRequestsGet,
	HideHelpCommand: true,
}

func handleSpendRequestsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := mercury.SpendRequestNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Spend.Requests.New(ctx, params, options...)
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
		Title:          "spend:requests create",
		Transform:      transform,
	})
}

func handleSpendRequestsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("spend-request-id") && len(unusedArgs) > 0 {
		cmd.Set("spend-request-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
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

	params := mercury.SpendRequestUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Spend.Requests.Update(
		ctx,
		cmd.Value("spend-request-id").(string),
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
		Title:          "spend:requests update",
		Transform:      transform,
	})
}

func handleSpendRequestsList(ctx context.Context, cmd *cli.Command) error {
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

	params := mercury.SpendRequestListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.Spend.Requests.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "spend:requests list",
			Transform:      transform,
		})
	} else {
		iter := client.Spend.Requests.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "spend:requests list",
			Transform:      transform,
		})
	}
}

func handleSpendRequestsCancel(ctx context.Context, cmd *cli.Command) error {
	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("spend-request-id") && len(unusedArgs) > 0 {
		cmd.Set("spend-request-id", unusedArgs[0])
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

	params := mercury.SpendRequestCancelParams{}

	return client.Spend.Requests.Cancel(
		ctx,
		cmd.Value("spend-request-id").(string),
		params,
		options...,
	)
}

func handleSpendRequestsDeny(ctx context.Context, cmd *cli.Command) error {
	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("spend-request-id") && len(unusedArgs) > 0 {
		cmd.Set("spend-request-id", unusedArgs[0])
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

	params := mercury.SpendRequestDenyParams{}

	return client.Spend.Requests.Deny(
		ctx,
		cmd.Value("spend-request-id").(string),
		params,
		options...,
	)
}

func handleSpendRequestsGet(ctx context.Context, cmd *cli.Command) error {
	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("spend-request-id") && len(unusedArgs) > 0 {
		cmd.Set("spend-request-id", unusedArgs[0])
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Spend.Requests.Get(ctx, cmd.Value("spend-request-id").(string), options...)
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
		Title:          "spend:requests get",
		Transform:      transform,
	})
}
