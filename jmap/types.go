package jmap

import (
	"bytes"
	"encoding/json"
)

const SessionURL = "https://api.fastmail.com/jmap/session"

// Namespaces lists all JMAP capability URIs needed for Fastmail operations.
var Namespaces = []string{
	"https://www.fastmail.com/dev/user",
	"https://www.fastmail.com/dev/rules",
	"https://www.fastmail.com/dev/customer",
	"https://www.fastmail.com/dev/calendars",
	"urn:ietf:params:jmap:quota",
	"urn:ietf:params:jmap:principals",
	"urn:ietf:params:jmap:calendars",
	"urn:ietf:params:jmap:submission",
	"urn:ietf:params:jmap:core",
	"https://www.fastmail.com/dev/compress",
	"https://www.fastmail.com/dev/performance",
	"urn:ietf:params:jmap:contacts",
	"urn:ietf:params:jmap:blob",
	"https://www.fastmail.com/dev/backup",
	"https://www.fastmail.com/dev/notes",
	"https://www.fastmail.com/dev/auth",
	"https://www.fastmail.com/dev/mail",
	"https://www.fastmail.com/dev/filenode",
	"https://www.fastmail.com/dev/blobext",
	"https://www.fastmail.com/dev/files",
	"urn:ietf:params:jmap:vacationresponse",
	"https://www.fastmail.com/dev/contacts",
	"urn:ietf:params:jmap:mail",
}

type SessionResponse struct {
	PrimaryAccounts map[string]string `json:"primaryAccounts"`
	APIURL          string            `json:"apiUrl"`
}

type Request struct {
	Using       []string `json:"using"`
	MethodCalls [][]any  `json:"methodCalls"`
}

type Response struct {
	MethodResponses [][]json.RawMessage `json:"methodResponses"`
	SessionState    string              `json:"sessionState,omitempty"`
}

type MethodError struct {
	Type        string `json:"type"`
	SubType     string `json:"subType,omitempty"`
	Description string `json:"description"`
}

type RuleCondition struct {
	LookHow string `json:"lookHow,omitempty"`
	LookFor string `json:"lookFor,omitempty"`
	LookIn  string `json:"lookIn,omitempty"`
}

type Rule struct {
	ID                 string          `json:"id,omitempty"`
	Name               string          `json:"name"`
	Conditions         []RuleCondition `json:"conditions"`
	Created            string          `json:"created,omitempty"`
	Updated            string          `json:"updated,omitempty"`
	SkipInbox          bool            `json:"skipInbox"`
	SnoozeUntil        json.RawMessage `json:"snoozeUntil"`
	Search             *string         `json:"search"`
	PreviousFileInName *string         `json:"previousFileInName"`
	Combinator         string          `json:"combinator"`
	RedirectTo         json.RawMessage `json:"redirectTo"`
	Stop               bool            `json:"stop"`
	IsEnabled          bool            `json:"isEnabled"`
	SortOrder          int             `json:"sortOrder"`
	MarkRead           bool            `json:"markRead"`
	Filter             json.RawMessage `json:"filter"`
	ShowNotification   bool            `json:"showNotification"`
	MarkFlagged        bool            `json:"markFlagged"`
	Discard            bool            `json:"discard"`
	FileIn             *string         `json:"fileIn"`
	MarkSpam           bool            `json:"markSpam"`
}

type Optional[T any] struct {
	Set   bool
	Null  bool
	Value T
}

func (o Optional[T]) IsZero() bool {
	return !o.Set
}

func (o Optional[T]) MarshalJSON() ([]byte, error) {
	if !o.Set || o.Null {
		return []byte("null"), nil
	}
	return json.Marshal(o.Value)
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Null = true
		var zero T
		o.Value = zero
		return nil
	}
	o.Null = false
	return json.Unmarshal(data, &o.Value)
}

type RulePatch struct {
	ID               Optional[string]          `json:"id,omitempty"`
	Name             Optional[string]          `json:"name,omitempty"`
	Conditions       Optional[[]RuleCondition] `json:"conditions,omitempty"`
	SkipInbox        Optional[bool]            `json:"skipInbox,omitempty"`
	SnoozeUntil      Optional[json.RawMessage] `json:"snoozeUntil,omitempty"`
	Search           Optional[string]          `json:"search,omitempty"`
	Combinator       Optional[string]          `json:"combinator,omitempty"`
	RedirectTo       Optional[json.RawMessage] `json:"redirectTo,omitempty"`
	Stop             Optional[bool]            `json:"stop,omitempty"`
	IsEnabled        Optional[bool]            `json:"isEnabled,omitempty"`
	SortOrder        Optional[int]             `json:"sortOrder,omitempty"`
	MarkRead         Optional[bool]            `json:"markRead,omitempty"`
	Filter           Optional[json.RawMessage] `json:"filter,omitempty"`
	ShowNotification Optional[bool]            `json:"showNotification,omitempty"`
	MarkFlagged      Optional[bool]            `json:"markFlagged,omitempty"`
	Discard          Optional[bool]            `json:"discard,omitempty"`
	FileIn           Optional[string]          `json:"fileIn,omitempty"`
	MarkSpam         Optional[bool]            `json:"markSpam,omitempty"`
}

func (p RulePatch) RuleID() string {
	if p.ID.Set && !p.ID.Null {
		return p.ID.Value
	}
	return ""
}

func (p RulePatch) Payload() (map[string]any, error) {
	out := map[string]any{}

	setOptional := func(key string, set bool, null bool, value any) {
		if !set {
			return
		}
		if null {
			out[key] = nil
			return
		}
		out[key] = value
	}

	setOptional("name", p.Name.Set, p.Name.Null, p.Name.Value)
	setOptional("conditions", p.Conditions.Set, p.Conditions.Null, p.Conditions.Value)
	setOptional("skipInbox", p.SkipInbox.Set, p.SkipInbox.Null, p.SkipInbox.Value)
	setOptional("snoozeUntil", p.SnoozeUntil.Set, p.SnoozeUntil.Null, p.SnoozeUntil.Value)
	setOptional("search", p.Search.Set, p.Search.Null, p.Search.Value)
	setOptional("combinator", p.Combinator.Set, p.Combinator.Null, p.Combinator.Value)
	setOptional("redirectTo", p.RedirectTo.Set, p.RedirectTo.Null, p.RedirectTo.Value)
	setOptional("stop", p.Stop.Set, p.Stop.Null, p.Stop.Value)
	setOptional("isEnabled", p.IsEnabled.Set, p.IsEnabled.Null, p.IsEnabled.Value)
	setOptional("sortOrder", p.SortOrder.Set, p.SortOrder.Null, p.SortOrder.Value)
	setOptional("markRead", p.MarkRead.Set, p.MarkRead.Null, p.MarkRead.Value)
	setOptional("filter", p.Filter.Set, p.Filter.Null, p.Filter.Value)
	setOptional("showNotification", p.ShowNotification.Set, p.ShowNotification.Null, p.ShowNotification.Value)
	setOptional("markFlagged", p.MarkFlagged.Set, p.MarkFlagged.Null, p.MarkFlagged.Value)
	setOptional("discard", p.Discard.Set, p.Discard.Null, p.Discard.Value)
	setOptional("fileIn", p.FileIn.Set, p.FileIn.Null, p.FileIn.Value)
	setOptional("markSpam", p.MarkSpam.Set, p.MarkSpam.Null, p.MarkSpam.Value)

	return out, nil
}

func (r Rule) CreatePayload() (map[string]any, error) {
	clone := r
	clone.ID = ""
	clone.Created = ""
	clone.Updated = ""
	clone.PreviousFileInName = nil
	b, err := json.Marshal(clone)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, err
	}
	delete(out, "id")
	delete(out, "created")
	delete(out, "updated")
	delete(out, "previousFileInName")
	return out, nil
}

type RuleGetResponse struct {
	AccountID string   `json:"accountId"`
	State     string   `json:"state"`
	List      []Rule   `json:"list"`
	NotFound  []string `json:"notFound,omitempty"`
}

type Mailbox struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	ParentID *string `json:"parentId,omitempty"`
	Role     *string `json:"role,omitempty"`
}

type MailboxGetResponse struct {
	AccountID string    `json:"accountId"`
	State     string    `json:"state"`
	List      []Mailbox `json:"list"`
	NotFound  []string  `json:"notFound,omitempty"`
}

type SieveBlock struct {
	ID              string `json:"id,omitempty"`
	SieveRequire    string `json:"sieveRequire,omitempty"`
	SieveAtStart    string `json:"sieveAtStart,omitempty"`
	SieveForBlocked string `json:"sieveForBlocked,omitempty"`
	SieveAtMiddle   string `json:"sieveAtMiddle,omitempty"`
	SieveForRules   string `json:"sieveForRules,omitempty"`
	SieveAtEnd      string `json:"sieveAtEnd,omitempty"`
}

type SieveBlocksGetResponse struct {
	AccountID string       `json:"accountId"`
	State     string       `json:"state"`
	List      []SieveBlock `json:"list"`
	NotFound  []string     `json:"notFound,omitempty"`
}

type ValidateSieveResponse struct {
	IsValid          bool   `json:"isValid"`
	ErrorDescription string `json:"errorDescription"`
}

type SetResponse struct {
	Created      map[string]map[string]any `json:"created,omitempty"`
	Updated      map[string]map[string]any `json:"updated,omitempty"`
	Destroyed    []string                  `json:"destroyed,omitempty"`
	NotCreated   map[string]MethodError    `json:"notCreated,omitempty"`
	NotUpdated   map[string]MethodError    `json:"notUpdated,omitempty"`
	NotDestroyed map[string]MethodError    `json:"notDestroyed,omitempty"`
}
