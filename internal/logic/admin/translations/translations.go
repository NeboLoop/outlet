// Package translations runs the admin API's translation actions for a
// sequence step or a transactional email, through the email package's
// translation functions. The caller checks the record is the brand's and
// passes its master version.
package translations

import (
	"context"
	"errors"

	"github.com/outlet-sh/outlet/internal/db"
	"github.com/outlet-sh/outlet/internal/errorx"
	"github.com/outlet-sh/outlet/internal/services/email"
	"github.com/outlet-sh/outlet/internal/types"
)

func info(t email.Translation) types.TranslationInfo {
	return types.TranslationInfo{
		Language: t.Language, Subject: t.Subject, HtmlBody: t.HTMLBody, PlainText: t.PlainText,
		SourceVersion: t.SourceVersion, Stale: t.Stale, UpdatedAt: t.UpdatedAt,
	}
}

func apiError(err error) error {
	switch {
	case errors.Is(err, email.ErrNoTranslation):
		return errorx.NewNotFoundError(err.Error())
	case errors.Is(err, email.ErrInvalidTranslation):
		return errorx.NewBadRequestError(err.Error())
	}
	return err
}

// List is every translation of id, and the master's version now.
func List(ctx context.Context, store *db.Store, of email.Translated, id string, master email.Content) (*types.ListTranslationsResponse, error) {
	all, err := email.ListTranslations(ctx, store, of, id, master)
	if err != nil {
		return nil, apiError(err)
	}
	out := &types.ListTranslationsResponse{MasterVersion: master.Version(), Translations: make([]types.TranslationInfo, 0, len(all))}
	for _, t := range all {
		out.Translations = append(out.Translations, info(t))
	}
	return out, nil
}

// Get is the translation of id in lang.
func Get(ctx context.Context, store *db.Store, of email.Translated, id, lang string, master email.Content) (*types.TranslationInfo, error) {
	t, err := email.GetTranslation(ctx, store, of, id, lang, master)
	if err != nil {
		return nil, apiError(err)
	}
	out := info(t)
	return &out, nil
}

// Set saves the request as the translation of id in its language.
func Set(ctx context.Context, store *db.Store, of email.Translated, id string, master email.Content, req *types.SetTranslationRequest) (*types.TranslationInfo, error) {
	t, err := email.SetTranslation(ctx, store, of, id, master, email.Translation{
		Language: req.Language, Subject: req.Subject, HTMLBody: req.HtmlBody, PlainText: req.PlainText,
	})
	if err != nil {
		return nil, apiError(err)
	}
	out := info(t)
	return &out, nil
}

// Delete removes the translation of id in lang.
func Delete(ctx context.Context, store *db.Store, of email.Translated, id, lang string) (*types.Response, error) {
	if err := email.DeleteTranslation(ctx, store, of, id, lang); err != nil {
		return nil, apiError(err)
	}
	return &types.Response{Success: true, Message: "Translation deleted"}, nil
}
