package tools

import (
	"context"
	"errors"
	"fmt"

	"github.com/outlet-sh/outlet/internal/mcp/mcpctx"
	"github.com/outlet-sh/outlet/internal/services/email"
)

// The email tool's translation resource (a sequence step's translations) and
// the transactional tool's translation actions both run here, through the
// email package's translation functions.

// TranslationOutput is one translation, for set and get.
type TranslationOutput struct {
	ID            string `json:"id"`             // the step or transactional email
	MasterVersion string `json:"master_version"` // the original's version now
	email.Translation
}

// TranslationListOutput is every translation of a step or transactional email.
type TranslationListOutput struct {
	ID            string              `json:"id"`
	MasterVersion string              `json:"master_version"`
	Translations  []email.Translation `json:"translations"`
	Total         int                 `json:"total"`
}

// TranslationSummary is one translation as a step's or email's get shows it.
type TranslationSummary struct {
	Language      string `json:"language"`
	SourceVersion string `json:"source_version"`
	Stale         bool   `json:"stale"` // the original changed since: still sent until replaced
}

// translationSummaries lists the translations of id for its get, or nil.
func translationSummaries(ctx context.Context, toolCtx *mcpctx.ToolContext, of email.Translated, id string, master email.Content) []TranslationSummary {
	all, err := email.ListTranslations(ctx, toolCtx.DB(), of, id, master)
	if err != nil {
		return nil
	}
	out := make([]TranslationSummary, 0, len(all))
	for _, t := range all {
		out = append(out, TranslationSummary{Language: t.Language, SourceVersion: t.SourceVersion, Stale: t.Stale})
	}
	return out
}

func translationError(err error) error {
	switch {
	case errors.Is(err, email.ErrNoTranslation):
		return mcpctx.NewNotFoundError(err.Error())
	case errors.Is(err, email.ErrInvalidTranslation):
		return mcpctx.NewValidationError(err.Error(), "language")
	}
	return err
}

// translationAction runs set, list, get or delete on the translations of
// the step or transactional email id, whose original is master. in is the
// translation set saves.
func translationAction(ctx context.Context, toolCtx *mcpctx.ToolContext, of email.Translated, action, id string, master email.Content, in email.Translation) (any, error) {
	switch action {
	case "list":
		all, err := email.ListTranslations(ctx, toolCtx.DB(), of, id, master)
		if err != nil {
			return nil, translationError(err)
		}
		return TranslationListOutput{ID: id, MasterVersion: master.Version(), Translations: all, Total: len(all)}, nil
	case "get":
		t, err := email.GetTranslation(ctx, toolCtx.DB(), of, id, in.Language, master)
		if err != nil {
			return nil, translationError(err)
		}
		return TranslationOutput{ID: id, MasterVersion: master.Version(), Translation: t}, nil
	case "set":
		t, err := email.SetTranslation(ctx, toolCtx.DB(), of, id, master, in)
		if err != nil {
			return nil, translationError(err)
		}
		return TranslationOutput{ID: id, MasterVersion: master.Version(), Translation: t}, nil
	case "delete":
		if err := email.DeleteTranslation(ctx, toolCtx.DB(), of, id, in.Language); err != nil {
			return nil, translationError(err)
		}
		return DeleteOutput{Success: true, Message: fmt.Sprintf("Translation %s of %s deleted", in.Language, id)}, nil
	}
	return nil, mcpctx.NewValidationError("action must be set, list, get or delete", "action")
}
