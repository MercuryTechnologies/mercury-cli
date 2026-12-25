// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/MercuryTechnologies/mercury-cli/internal/apiquery"
	"github.com/MercuryTechnologies/mercury-cli/internal/requestflag"
	"github.com/MercuryTechnologies/mercury-go"
	"github.com/urfave/cli/v3"
)

var transactionsAttachmentsAttach = cli.Command{
	Name:    "attach",
	Usage:   "Upload a file attachment to a transaction. The file is uploaded via\nmultipart/form-data. Supported file types include PDF, images (PNG, JPG, GIF),\nand common document formats.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "transaction-id",
			Required:  true,
			PathParam: "transactionId",
		},
		&requestflag.Flag[string]{
			Name:      "file",
			Usage:     "The file to upload",
			Required:  true,
			BodyPath:  "file",
			FileInput: true,
		},
		&requestflag.Flag[string]{
			Name:     "attachment-type",
			Usage:    "Type of attachment: 'receipt', 'bill', or 'other'. Defaults to 'other'.",
			BodyPath: "attachmentType",
		},
	},
	Action:          handleTransactionsAttachmentsAttach,
	HideHelpCommand: true,
}

var transactionsAttachmentsDetach = cli.Command{
	Name:    "detach",
	Usage:   "Remove a receipt attachment from a transaction, whether attached manually or\nauto-matched. Only the member who owns the attachment can remove it; admins\ncannot remove another member's receipt. To correct a wrongly attached receipt,\nremove it here, then upload a new file with createAttachmentUploadUrl and attach\nit with attachUploadToTransaction (reattaching the same attachmentId to this\ntransaction returns 409 while another transaction still links it, or 404 once\nits last link is removed). Removing the last qualifying receipt rechecks the\ntransaction's receipt requirement and can reopen a receipt task. Links to other\ntransactions stay intact, the stored file is retained, and the attachment record\nis soft-deleted only after its last active link is removed. On getReceipt, match\nhistory keeps status `matched` and `matchedTransactionId` while\n`matchedAttachmentId` is omitted; a manual Gmail scan can match it again.\nRemoval does not undo an accounting export. Repeating a removal that already\nsucceeded returns 404 and leaves state unchanged; after an ambiguous response,\nreread the transaction (scoped tokens also need `transactions:read`) before\nassuming success. The token needs the `transactions:update` scope or Read and\nWrite access (`receipts:manage` alone is insufficient) and transaction edit\naccess.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "transaction-id",
			Usage:     "ID of the transaction to remove the receipt from. Use the transaction's `id`, or `matchedTransactionId` paired with `matchedAttachmentId` from getReceipt.",
			Required:  true,
			PathParam: "transactionId",
		},
		&requestflag.Flag[string]{
			Name:      "attachment-id",
			Usage:     "ID of the receipt attachment on the transaction. Use `attachments[].id` from the transaction or the live `matchedAttachmentId` from getReceipt. Do not pass a receipt upload ID, check image, filename, or guessed ID.",
			Required:  true,
			PathParam: "attachmentId",
		},
	},
	Action:          handleTransactionsAttachmentsDetach,
	HideHelpCommand: true,
}

func handleTransactionsAttachmentsAttach(ctx context.Context, cmd *cli.Command) error {
	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("transaction-id") && len(unusedArgs) > 0 {
		cmd.Set("transaction-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatRepeat,
		MultipartFormEncoded,
		false,
	)
	if err != nil {
		return err
	}

	params := mercury.TransactionAttachmentAttachParams{}

	return client.Transactions.Attachments.Attach(
		ctx,
		cmd.Value("transaction-id").(string),
		params,
		options...,
	)
}

func handleTransactionsAttachmentsDetach(ctx context.Context, cmd *cli.Command) error {
	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("attachment-id") && len(unusedArgs) > 0 {
		cmd.Set("attachment-id", unusedArgs[0])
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

	params := mercury.TransactionAttachmentDetachParams{
		TransactionID: cmd.Value("transaction-id").(string),
	}

	return client.Transactions.Attachments.Detach(
		ctx,
		cmd.Value("attachment-id").(string),
		params,
		options...,
	)
}
