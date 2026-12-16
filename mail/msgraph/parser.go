package msgraph

import (
	"fmt"

	"github.com/daarxwalker/enjin/internal/mailmessage"
	"github.com/daarxwalker/enjin/mail"
)

const (
	contentTypeHTML    = "HTML"
	contentTypeText    = "Text"
	fileAttachmentType = "#microsoft.graph.fileAttachment"
)

type parser struct{}

func (p parser) parse(envelope mail.Envelope, raw []byte) (messageAPIRow, error) {
	var zero messageAPIRow
	message, err := mailmessage.Parse(envelope, raw)
	if err != nil {
		return zero, fmt.Errorf("parse message failed: %w", err)
	}
	body := bodyAPIRow{ContentType: contentTypeText, Content: message.Text}
	if message.HTML != "" {
		body = bodyAPIRow{ContentType: contentTypeHTML, Content: message.HTML}
	}
	attachments := make([]attachmentAPIRow, 0, len(message.Embeds)+len(message.Attachments))
	for _, file := range message.Embeds {
		attachment := p.createAttachment(file)
		attachment.ContentID = file.ContentID
		attachment.IsInline = true
		attachments = append(attachments, attachment)
	}
	for _, file := range message.Attachments {
		attachments = append(attachments, p.createAttachment(file))
	}
	return messageAPIRow{
		From:        p.createRecipient(message.From),
		Body:        body,
		Subject:     message.Subject,
		To:          p.createRecipients(message.To),
		Cc:          p.createRecipients(message.Cc),
		Bcc:         p.createRecipients(message.Bcc),
		ReplyTo:     p.createRecipients(message.ReplyTo),
		Attachments: attachments,
	}, nil
}

func (p parser) createAttachment(file mailmessage.File) attachmentAPIRow {
	return attachmentAPIRow{
		Type:         fileAttachmentType,
		Name:         file.Name,
		ContentType:  file.ContentType,
		ContentBytes: file.Bytes,
	}
}

func (p parser) createRecipients(contacts []mailmessage.Contact) []recipientAPIRow {
	recipients := make([]recipientAPIRow, 0, len(contacts))
	for _, contact := range contacts {
		recipients = append(recipients, p.createRecipient(contact))
	}
	return recipients
}

func (p parser) createRecipient(contact mailmessage.Contact) recipientAPIRow {
	return recipientAPIRow{EmailAddress: addressAPIRow{Address: contact.Address, Name: contact.Name}}
}
