package email

import (
	"context"
	"fmt"
	"strings"
)

// Unblock sends to an address from the brand again. It lifts the block on
// the brand's contact at the address and the address's bounce and complaint
// records (db.Store.Unblock), then asks each Amazon SES account the brand
// sends through to take the address off its suppression list
// (ForgetRecipient): SES would otherwise drop the mail and report a
// permanent bounce, which blocks the address again. It is the one unblock,
// for the API and MCP, and works for an address that never became a contact
// too. The brand's suppressed emails and blocked domains stay (they are
// lifted on the blocklist), and so do other brands' contacts at the address
// until each is unblocked there. It returns what the providers could not
// do; that does not undo the unblock.
func (s *Service) Unblock(ctx context.Context, orgID, address string) ([]ProviderErasure, error) {
	address = strings.ToLower(strings.TrimSpace(address))
	if err := s.db.Unblock(ctx, orgID, address); err != nil {
		return nil, fmt.Errorf("unblock %s: %w", address, err)
	}
	results, err := s.ForgetRecipient(ctx, orgID, address)
	if err != nil {
		return []ProviderErasure{{Provider: "Email providers", Result: "Couldn't ask them: " + err.Error(), Failed: true}}, nil
	}
	var failed []ProviderErasure
	for _, r := range results {
		if r.Failed {
			failed = append(failed, r)
		}
	}
	return failed, nil
}
