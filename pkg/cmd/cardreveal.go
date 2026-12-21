package cmd

// cardreveal.go — Hand-written override for `mercury cards reveal`.
//
// Card details no longer pass through Mercury. The API returns a short-lived
// signed Lithic URL (POST /cards/{cardId}/reveal-url), and the CLI fetches the
// card details from Lithic itself. The command prints the same JSON the
// previous reveal endpoint returned, so its output does not change:
//
//	{"cardNumber": "...", "expiration": {"month": 4, "year": 2029}, "cvc": "..."}
//
// This file is NOT generated. The generated cardsReveal command keeps its name,
// flags and help text; only its Action is replaced.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/MercuryTechnologies/mercury-cli/internal/apiquery"
	mercury "github.com/MercuryTechnologies/mercury-go"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

func init() {
	cardsReveal.Action = handleCardsRevealViaURL
}

// lithicRevealClient fetches signed reveal URLs. It is a plain client so that
// no Mercury credentials or headers are ever sent to Lithic.
var lithicRevealClient = &http.Client{Timeout: 30 * time.Second}

// revealURLResponse is the response of POST /cards/{cardId}/reveal-url.
type revealURLResponse struct {
	RevealURL string `json:"revealUrl"`
}

// lithicCardDetails is what Lithic returns for a signed reveal URL requested
// with `Accept: application/json` (the same format mercury-web reads).
type lithicCardDetails struct {
	Pan      string `json:"pan"`
	ExpMonth string `json:"exp_month"`
	ExpYear  string `json:"exp_year"`
	Cvv      string `json:"cvv"`
}

type revealedCardExpiration struct {
	Month int `json:"month"`
	Year  int `json:"year"`
}

// revealedCard is the previous reveal endpoint's response shape, in its field
// order.
type revealedCard struct {
	CardNumber string                 `json:"cardNumber"`
	Expiration revealedCardExpiration `json:"expiration"`
	Cvc        string                 `json:"cvc"`
}

func handleCardsRevealViaURL(ctx context.Context, cmd *cli.Command) error {
	client := mercury.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("card-id") && len(unusedArgs) > 0 {
		cmd.Set("card-id", unusedArgs[0])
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

	card, err := revealCard(ctx, &client, lithicRevealClient, cmd.Value("card-id").(string), options...)
	if err != nil {
		return err
	}
	res, err := json.Marshal(card)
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
		Title:          "cards reveal",
		Transform:      transform,
	})
}

// revealCard asks Mercury for a signed reveal URL, fetches the card details
// from it and returns them in the previous reveal endpoint's shape.
func revealCard(ctx context.Context, client *mercury.Client, httpClient *http.Client, cardID string, opts ...option.RequestOption) (revealedCard, error) {
	if cardID == "" {
		return revealedCard{}, errors.New("missing required cardId parameter")
	}

	var res revealURLResponse
	path := fmt.Sprintf("cards/%s/reveal-url", url.PathEscape(cardID))
	if err := client.Post(ctx, path, nil, &res, opts...); err != nil {
		return revealedCard{}, err
	}
	if res.RevealURL == "" {
		return revealedCard{}, errors.New("card reveal response did not include a reveal URL")
	}

	details, err := fetchLithicCardDetails(ctx, httpClient, res.RevealURL)
	if err != nil {
		return revealedCard{}, err
	}
	return details.toRevealedCard()
}

func fetchLithicCardDetails(ctx context.Context, httpClient *http.Client, revealURL string) (lithicCardDetails, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, revealURL, nil)
	if err != nil {
		return lithicCardDetails{}, fmt.Errorf("invalid card reveal URL: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		// Drop the URL from the error: it grants access to the card until it expires.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return lithicCardDetails{}, fmt.Errorf("fetching card details: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return lithicCardDetails{}, fmt.Errorf("fetching card details: unexpected status %s", resp.Status)
	}

	var details lithicCardDetails
	if err := json.NewDecoder(resp.Body).Decode(&details); err != nil {
		return lithicCardDetails{}, fmt.Errorf("fetching card details: could not parse response: %w", err)
	}
	return details, nil
}

func (d lithicCardDetails) toRevealedCard() (revealedCard, error) {
	if d.Pan == "" || d.Cvv == "" {
		return revealedCard{}, errors.New("fetching card details: response is missing the card number or CVC")
	}
	month, err := strconv.Atoi(strings.TrimSpace(d.ExpMonth))
	if err != nil || month < 1 || month > 12 {
		return revealedCard{}, fmt.Errorf("fetching card details: invalid expiration month %q", d.ExpMonth)
	}
	year, err := strconv.Atoi(strings.TrimSpace(d.ExpYear))
	if err != nil || year <= 0 {
		return revealedCard{}, fmt.Errorf("fetching card details: invalid expiration year %q", d.ExpYear)
	}
	return revealedCard{
		CardNumber: d.Pan,
		Expiration: revealedCardExpiration{Month: month, Year: year},
		Cvc:        d.Cvv,
	}, nil
}
