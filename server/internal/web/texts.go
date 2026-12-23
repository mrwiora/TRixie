package web

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
)

// texts are the words on the finder pages. To add a language, add an entry to
// languages. {item} is replaced by the item code.
type texts struct {
	FoundTitle, FoundText, NoContact   string
	Email, Call, SMS, WhatsApp         string
	Subject, Message                   string
	UnknownTitle, UnknownText          string
	HomeTitle, HomeText, HomeOwnerLink string
}

var languages = map[string]texts{
	"en": {
		FoundTitle: "You found something!",
		FoundText:  "Thank you for scanning the sticker. Please contact the owner:",
		NoContact:  "Unfortunately no contact is stored for this item.",
		Email:      "Email", Call: "Call", SMS: "SMS", WhatsApp: "WhatsApp",
		Subject:       "Found your item ({item})",
		Message:       "Hello! I found your item ({item}).",
		UnknownTitle:  "Unknown sticker",
		UnknownText:   "No item belongs to this link. Please scan the QR code again. If it is damaged, the link may be incomplete.",
		HomeTitle:     "Found something?",
		HomeText:      "Scan the QR code on the item. It leads you to the owner.",
		HomeOwnerLink: "Manage my items",
	},
	"de": {
		FoundTitle: "Sie haben etwas gefunden!",
		FoundText:  "Danke, dass Sie den Aufkleber gescannt haben. Bitte melden Sie sich hier:",
		NoContact:  "Leider ist für diesen Gegenstand kein Kontakt hinterlegt.",
		Email:      "E-Mail", Call: "Anrufen", SMS: "SMS", WhatsApp: "WhatsApp",
		Subject:       "Gegenstand gefunden ({item})",
		Message:       "Hallo! Ich habe Ihren Gegenstand ({item}) gefunden.",
		UnknownTitle:  "Unbekannter Aufkleber",
		UnknownText:   "Zu diesem Link gehört kein Gegenstand. Bitte scannen Sie den QR-Code noch einmal. Ist er beschädigt, kann der Link unvollständig sein.",
		HomeTitle:     "Etwas gefunden?",
		HomeText:      "Scannen Sie den QR-Code auf dem Gegenstand. Er führt Sie zum Besitzer.",
		HomeOwnerLink: "Meine Gegenstände verwalten",
	},
}

// language picks the best language for an Accept-Language header.
func language(header string) (string, texts) {
	type choice struct {
		code    string
		quality float64
	}
	var choices []choice
	for part := range strings.SplitSeq(header, ",") {
		tag, parameter, _ := strings.Cut(strings.TrimSpace(part), ";")
		code, _, _ := strings.Cut(strings.ToLower(tag), "-")
		quality := 1.0
		if value, ok := strings.CutPrefix(strings.TrimSpace(parameter), "q="); ok {
			quality, _ = strconv.ParseFloat(value, 64)
		}
		if _, known := languages[code]; known && quality > 0 {
			choices = append(choices, choice{code, quality})
		}
	}
	slices.SortStableFunc(choices, func(a, b choice) int { return cmp.Compare(b.quality, a.quality) })
	if len(choices) == 0 {
		return "en", languages["en"]
	}
	return choices[0].code, languages[choices[0].code]
}
