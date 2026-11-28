package db

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
)

// Custom fields are defined per list and their values kept per list
// subscription (custom_fields, custom_field_values). A contact's fields are
// those of every list they are on.

// SaveContactFields saves custom field values on each of a contact's list
// subscriptions whose list defines the field, and returns the keys it saved
// on at least one list, sorted. A key no list of theirs defines is not saved.
func (s *Store) SaveContactFields(ctx context.Context, contactID string, values map[string]string) ([]string, error) {
	if len(values) == 0 {
		return nil, nil
	}
	subs, err := s.ListContactSubscriptions(ctx, contactID)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	valuesJSON, err := json.Marshal(values)
	if err != nil {
		return nil, err
	}
	var saved []string
	for _, sub := range subs {
		fields, err := s.ListCustomFieldsByList(ctx, sub.ListID)
		if err != nil {
			return saved, fmt.Errorf("custom fields of list %d: %w", sub.ListID, err)
		}
		defined := false
		for _, f := range fields {
			if _, ok := values[f.FieldKey]; ok {
				defined = true
				if !slices.Contains(saved, f.FieldKey) {
					saved = append(saved, f.FieldKey)
				}
			}
		}
		if !defined {
			continue
		}
		if err := s.BulkCreateCustomFieldValues(ctx, BulkCreateCustomFieldValuesParams{
			SubscriberID: sub.ID, ValuesJson: string(valuesJSON), ListID: sub.ListID,
		}); err != nil {
			return saved, fmt.Errorf("save custom fields on list %d: %w", sub.ListID, err)
		}
	}
	slices.Sort(saved)
	return saved, nil
}

// ContactFields is a contact's custom field values across their lists, by
// field key. When two lists hold different values for one key, either may be
// returned.
func (s *Store) ContactFields(ctx context.Context, contactID string) (map[string]string, error) {
	subs, err := s.ListContactSubscriptions(ctx, contactID)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, sub := range subs {
		rows, err := s.GetSubscriberCustomFieldsForMerge(ctx, sub.ID)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			if r.Value.Valid {
				out[r.FieldKey] = r.Value.String
			}
		}
	}
	return out, nil
}
