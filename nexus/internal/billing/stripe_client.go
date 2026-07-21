package billing

import (
	"fmt"

	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/client"
)

// StripeClient wraps the Stripe SDK's client — same thin-wrapper
// pattern as every other external dependency in NEXUS (docker.Client,
// redis.Client, postgres.DB). Callers depend on this type, not
// directly on stripe-go's API surface.
type StripeClient struct {
	sc *client.API
}

func NewStripeClient(secretKey string) *StripeClient {
	sc := &client.API{}
	sc.Init(secretKey, nil)
	return &StripeClient{sc: sc}
}

// CreateCustomer creates a Stripe Customer representing one NEXUS
// organization. Called once per organization (see CreateOrganization
// handler) — the returned Stripe customer ID is stored on the
// organization row so all future invoices reference it.
func (c *StripeClient) CreateCustomer(name, email string) (string, error) {
	params := &stripe.CustomerParams{
		Name:  stripe.String(name),
		Email: stripe.String(email),
	}

	cust, err := c.sc.Customers.New(params)
	if err != nil {
		return "", fmt.Errorf("failed to create stripe customer: %w", err)
	}
	return cust.ID, nil
}

// CreateAndFinalizeInvoice creates a Stripe invoice for the given
// customer with a single line item representing the computed NEXUS
// usage cost, then finalizes it (moves it from draft to "open" —
// finalized invoices are what can actually be paid). costCents comes
// from billing.CalculateCost — Stripe's amount is in the smallest
// currency unit already, so no further conversion is needed for USD
// cents.
func (c *StripeClient) CreateAndFinalizeInvoice(customerID string, costCents float64, description string) (string, error) {
	if costCents <= 0 {
		return "", fmt.Errorf("cannot invoice a non-positive amount: %f", costCents)
	}

	amountCents := int64(costCents * 100) // costCents is currently in whole cents already from CalculateCost;
	// NOTE: naming inherited from earlier billing code where
	// CalculateCost's output was informally called "cents" but is
	// actually already a decimal currency amount, not integer cents.
	// This multiplication corrects that mismatch for Stripe, which
	// strictly requires integer minor-unit amounts (e.g. actual cents
	// for USD). Worth reconciling billing.CalculateCost's naming in a
	// follow-up so this conversion isn't needed here at all.

	itemParams := &stripe.InvoiceItemParams{
		Customer:    stripe.String(customerID),
		Amount:      stripe.Int64(amountCents),
		Currency:    stripe.String(string(stripe.CurrencyUSD)),
		Description: stripe.String(description),
	}
	if _, err := c.sc.InvoiceItems.New(itemParams); err != nil {
		return "", fmt.Errorf("failed to create invoice item: %w", err)
	}

	invParams := &stripe.InvoiceParams{
		Customer: stripe.String(customerID),
	}
	inv, err := c.sc.Invoices.New(invParams)
	if err != nil {
		return "", fmt.Errorf("failed to create invoice: %w", err)
	}

	finalized, err := c.sc.Invoices.FinalizeInvoice(inv.ID, nil)
	if err != nil {
		return "", fmt.Errorf("failed to finalize invoice: %w", err)
	}

	return finalized.ID, nil
}