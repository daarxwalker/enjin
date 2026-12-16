package msgraph

import (
	"net/http"
	"time"
)

type token struct {
	expiresAt time.Time
	value     string
}

type response struct {
	header http.Header
	body   []byte
	status int
}

type tokenAPIRow struct {
	AccessToken      string `json:"access_token"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
	ErrorCodes       []int  `json:"error_codes"`
	ExpiresIn        int    `json:"expires_in"`
}

type emailAPIRow struct {
	Message         messageAPIRow `json:"message"`
	SaveToSentItems bool          `json:"saveToSentItems"`
}

type messageAPIRow struct {
	From        recipientAPIRow    `json:"from"`
	Body        bodyAPIRow         `json:"body"`
	Subject     string             `json:"subject"`
	To          []recipientAPIRow  `json:"toRecipients"`
	Cc          []recipientAPIRow  `json:"ccRecipients,omitempty"`
	Bcc         []recipientAPIRow  `json:"bccRecipients,omitempty"`
	ReplyTo     []recipientAPIRow  `json:"replyTo,omitempty"`
	Attachments []attachmentAPIRow `json:"attachments,omitempty"`
}

type bodyAPIRow struct {
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
}

type recipientAPIRow struct {
	EmailAddress addressAPIRow `json:"emailAddress"`
}

type addressAPIRow struct {
	Address string `json:"address"`
	Name    string `json:"name,omitempty"`
}

type attachmentAPIRow struct {
	Type         string `json:"@odata.type"`
	Name         string `json:"name"`
	ContentType  string `json:"contentType,omitempty"`
	ContentID    string `json:"contentId,omitempty"`
	ContentBytes []byte `json:"contentBytes"`
	IsInline     bool   `json:"isInline,omitempty"`
}

type errorAPIRow struct {
	Error errorDetailAPIRow `json:"error"`
}

type errorDetailAPIRow struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
