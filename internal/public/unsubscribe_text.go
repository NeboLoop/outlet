package public

import (
	"fmt"
	"html"
	"html/template"
	"maps"
	"slices"

	"github.com/outlet-sh/outlet/internal/services/email"
)

// unsubscribeText is the words of the unsubscribe pages in one language.
// Confirm and Done take the email address and the list name, in that order.
type unsubscribeText struct {
	Title     string // the confirmation page's title
	Heading   string
	Confirm   string
	Button    string
	DoneTitle string // the unsubscribed page's title
	Done      string
	AllEmails string // the list name when the send had no list
	Powered   string
}

// unsubscribeTexts holds the pages in each language they are written in; a
// contact whose language isn't here gets English.
var unsubscribeTexts = map[string]unsubscribeText{
	"en": {
		Title: "Unsubscribe", Heading: "Unsubscribe?",
		Confirm:   "Are you sure you want to unsubscribe %s from %s? You will no longer receive emails from this list.",
		Button:    "Unsubscribe",
		DoneTitle: "Unsubscribed", Done: "%s has been unsubscribed from %s. You will no longer receive emails from this list.",
		AllEmails: "all emails", Powered: "Powered by",
	},
	"es": {
		Title: "Cancelar suscripción", Heading: "¿Cancelar la suscripción?",
		Confirm:   "¿Seguro que quieres dar de baja %s de %s? Ya no recibirás correos de esta lista.",
		Button:    "Cancelar suscripción",
		DoneTitle: "Suscripción cancelada", Done: "%s se ha dado de baja de %s. Ya no recibirás correos de esta lista.",
		AllEmails: "todos los correos", Powered: "Con la tecnología de",
	},
	"pt": {
		Title: "Cancelar inscrição", Heading: "Cancelar inscrição?",
		Confirm:   "Tem certeza de que deseja cancelar a inscrição de %s em %s? Você não receberá mais e-mails desta lista.",
		Button:    "Cancelar inscrição",
		DoneTitle: "Inscrição cancelada", Done: "A inscrição de %s em %s foi cancelada. Você não receberá mais e-mails desta lista.",
		AllEmails: "todos os e-mails", Powered: "Com tecnologia de",
	},
	"fr": {
		Title: "Se désabonner", Heading: "Se désabonner ?",
		Confirm:   "Voulez-vous vraiment désabonner %s de %s ? Vous ne recevrez plus d'e-mails de cette liste.",
		Button:    "Se désabonner",
		DoneTitle: "Désabonné", Done: "%s a été désabonné de %s. Vous ne recevrez plus d'e-mails de cette liste.",
		AllEmails: "tous les e-mails", Powered: "Propulsé par",
	},
	"de": {
		Title: "Abmelden", Heading: "Abmelden?",
		Confirm:   "Möchten Sie %s wirklich von %s abmelden? Sie erhalten dann keine E-Mails mehr von dieser Liste.",
		Button:    "Abmelden",
		DoneTitle: "Abgemeldet", Done: "%s wurde von %s abgemeldet. Sie erhalten keine E-Mails mehr von dieser Liste.",
		AllEmails: "allen E-Mails", Powered: "Bereitgestellt von",
	},
	"it": {
		Title: "Annulla iscrizione", Heading: "Annullare l'iscrizione?",
		Confirm:   "Vuoi davvero annullare l'iscrizione di %s a %s? Non riceverai più email da questa lista.",
		Button:    "Annulla iscrizione",
		DoneTitle: "Iscrizione annullata", Done: "L'iscrizione di %s a %s è stata annullata. Non riceverai più email da questa lista.",
		AllEmails: "tutte le email", Powered: "Realizzato con",
	},
	"nl": {
		Title: "Afmelden", Heading: "Afmelden?",
		Confirm:   "Weet je zeker dat je %s wilt afmelden voor %s? Je ontvangt dan geen e-mails meer van deze lijst.",
		Button:    "Afmelden",
		DoneTitle: "Afgemeld", Done: "%s is afgemeld voor %s. Je ontvangt geen e-mails meer van deze lijst.",
		AllEmails: "alle e-mails", Powered: "Mogelijk gemaakt door",
	},
}

// unsubscribePage is what the unsubscribe pages show a contact whose
// language is lang (the exact language, else its base, else English).
func unsubscribePage(lang, address, listName, orgName, token string) map[string]any {
	lang = email.PickLanguage(lang, slices.Collect(maps.Keys(unsubscribeTexts)))
	if lang == "" {
		lang = "en"
	}
	t := unsubscribeTexts[lang]
	if listName == "" {
		listName = t.AllEmails
	}
	addr := `<span class="email">` + html.EscapeString(address) + `</span>`
	list := `<strong>` + html.EscapeString(listName) + `</strong>`
	return map[string]any{
		"Lang":     lang,
		"T":        t,
		"Confirm":  template.HTML(fmt.Sprintf(t.Confirm, addr, list)),
		"Done":     template.HTML(fmt.Sprintf(t.Done, addr, list)),
		"Email":    address,
		"ListName": listName,
		"OrgName":  orgName,
		"Token":    token,
	}
}
