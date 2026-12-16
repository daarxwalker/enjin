package brevo

import (
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/daarxwalker/enjin/internal/mailmessage"
	"github.com/daarxwalker/enjin/mail"
)

var (
	ErrEmbedsUnsupported = errors.New("brevo api does not support embedded files")
	ErrMultipleReplyTo   = errors.New("brevo api supports only one reply-to address")
)

type parser struct{}

func (p parser) parse(envelope mail.Envelope, raw []byte) (emailAPIRow, error) {
	var zero emailAPIRow
	message, err := mailmessage.Parse(envelope, raw)
	if err != nil {
		return zero, fmt.Errorf("parse message failed: %w", err)
	}
	if len(message.Embeds) > 0 {
		return zero, fmt.Errorf("read embedded files failed: %w", ErrEmbedsUnsupported)
	}
	if len(message.ReplyTo) > 1 {
		return zero, fmt.Errorf("read reply-to failed: %w", ErrMultipleReplyTo)
	}
	email := emailAPIRow{
		Sender:      contactAPIRow{Email: message.From.Address, Name: message.From.Name},
		Subject:     message.Subject,
		HTMLContent: message.HTML,
		TextContent: message.Text,
		To:          p.createContacts(message.To),
		Cc:          p.createContacts(message.Cc),
		Bcc:         p.createContacts(message.Bcc),
	}
	if len(message.ReplyTo) == 1 {
		email.ReplyTo = contactAPIRow{Email: message.ReplyTo[0].Address, Name: message.ReplyTo[0].Name}
	}
	for _, file := range message.Attachments {
		email.Attachments = append(
			email.Attachments,
			attachmentAPIRow{Name: file.Name, Content: base64.StdEncoding.EncodeToString(file.Bytes)},
		)
	}
	return email, nil
}

func (p parser) createContacts(contacts []mailmessage.Contact) []contactAPIRow {
	rows := make([]contactAPIRow, 0, len(contacts))
	for _, contact := range contacts {
		rows = append(rows, contactAPIRow{Email: contact.Address, Name: contact.Name})
	}
	return rows
}
