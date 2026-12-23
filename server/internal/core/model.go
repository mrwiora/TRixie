// Package core contains TRixie's data model and rules, independent of storage and HTTP.
package core

import (
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// A Workspace is one closed collection of owners and items, for example a
// household. One installation can hold several; they never see each other.
type Workspace struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	Label     LabelSettings `json:"label"`
	CreatedAt time.Time     `json:"createdAt"`
}

type LabelSettings struct {
	Tape    int    `json:"tape"`
	HalfCut bool   `json:"halfCut"`
	Text    string `json:"text"` // "none", "code" or "description"
}

// Channels an owner can be reached by.
const (
	ChannelEmail    = "email"
	ChannelCall     = "call"
	ChannelSMS      = "sms"
	ChannelWhatsApp = "whatsapp"
)

type Owner struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Phone    string   `json:"phone"`
	Channels []string `json:"channels"`
}

type Item struct {
	ID          string     `json:"id"`
	Code        string     `json:"code"`
	Description string     `json:"description"`
	OwnerIDs    []string   `json:"ownerIds"`
	CreatedAt   time.Time  `json:"createdAt"`
	PrintedAt   *time.Time `json:"printedAt"`
	// Token is the unguessable part of the item's sticker URL.
	Token string `json:"token"`
	// LegacyLinks are the stickers printed by TRixie 1, as "<code>?sig=<signature>".
	LegacyLinks []string `json:"legacyLinks,omitempty"`
}

// A Prefix numbers items automatically: KEY-1, KEY-2, ...
type Prefix struct {
	Name string `json:"name"`
	Next int    `json:"next"`
}

// An AccessKey opens one workspace. The secret itself is never stored.
type AccessKey struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	Hash      string    `json:"hash,omitempty"`
}

// Error is a problem the user can act on. Code is stable and used for translation.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

func invalid(message string) error { return &Error{"invalid", message} }

var (
	ErrNotFound     = &Error{"not_found", "not found"}
	ErrUnauthorized = &Error{"unauthorized", "the access key is not valid"}
	ErrCodeTaken    = &Error{"code_taken", "this item code is already in use"}
	ErrOwnerInUse   = &Error{"owner_in_use", "this owner still has items"}
	ErrPrefixExists = &Error{"prefix_exists", "this prefix already exists"}
	ErrLastKey      = &Error{"last_key", "the last access key cannot be deleted"}
	ErrBusy         = &Error{"busy", "someone else is changing the same data, please try again"}
)

var (
	codePattern  = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{N}._-]*$`)
	phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 ()/.-]{2,}$`)
)

func validText(value string, max int) bool { return utf8.RuneCountInString(value) <= max }

func validateCode(code string, max int) error {
	if !codePattern.MatchString(code) || !validText(code, max) {
		return invalid("codes start with a letter or digit and contain only letters, digits, dots, dashes and underscores")
	}
	return nil
}

func validateName(name string) error {
	if name == "" || !validText(name, 100) {
		return invalid("a name of up to 100 characters is required")
	}
	return nil
}

func (l LabelSettings) validate() error {
	if !slices.Contains([]int{6, 9, 12, 18, 24}, l.Tape) {
		return invalid("unknown tape width")
	}
	if !slices.Contains([]string{"none", "code", "description"}, l.Text) {
		return invalid("unknown label text")
	}
	return nil
}

func (o *Owner) normalize() error {
	o.Name, o.Email, o.Phone = strings.TrimSpace(o.Name), strings.TrimSpace(o.Email), strings.TrimSpace(o.Phone)
	if err := validateName(o.Name); err != nil {
		return err
	}
	if o.Email != "" {
		if address, err := mail.ParseAddress(o.Email); err != nil || address.Address != o.Email || !validText(o.Email, 254) {
			return invalid("the email address is not valid")
		}
	}
	if o.Phone != "" && (!phonePattern.MatchString(o.Phone) || !validText(o.Phone, 40)) {
		return invalid("the phone number is not valid")
	}
	if len(o.Channels) == 0 {
		return invalid("choose at least one way to be contacted")
	}
	seen := map[string]bool{}
	for _, channel := range o.Channels {
		switch channel {
		case ChannelEmail:
			if o.Email == "" {
				return invalid("contact by email needs an email address")
			}
		case ChannelCall, ChannelSMS:
			if o.Phone == "" {
				return invalid("contact by phone needs a phone number")
			}
		case ChannelWhatsApp:
			if !strings.HasPrefix(o.Phone, "+") {
				return invalid("WhatsApp needs a phone number with country code, like +49")
			}
		default:
			return invalid("unknown contact channel")
		}
		if seen[channel] {
			return invalid("duplicate contact channel")
		}
		seen[channel] = true
	}
	return nil
}
