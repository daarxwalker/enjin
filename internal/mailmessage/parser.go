package mailmessage

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	netmail "net/mail"
	"net/textproto"
	"strings"

	"github.com/daarxwalker/enjin/mail"
)

type parser struct{}

func Parse(envelope mail.Envelope, raw []byte) (Message, error) {
	return parser{}.parse(envelope, raw)
}

func (p parser) parse(envelope mail.Envelope, raw []byte) (Message, error) {
	var (
		zero   Message
		parsed Message
		err    error
	)
	message, err := netmail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return zero, fmt.Errorf("read message failed: %w", err)
	}
	from, err := netmail.ParseAddress(message.Header.Get("From"))
	if err != nil {
		return zero, fmt.Errorf("parse from address failed: %w", err)
	}
	parsed.From = Contact{Address: from.Address, Name: from.Name}
	if parsed.To, err = p.parseContacts(message.Header, "To"); err != nil {
		return zero, fmt.Errorf("parse recipients failed: %w", err)
	}
	if parsed.Cc, err = p.parseContacts(message.Header, "Cc"); err != nil {
		return zero, fmt.Errorf("parse copy recipients failed: %w", err)
	}
	if parsed.ReplyTo, err = p.parseContacts(message.Header, "Reply-To"); err != nil {
		return zero, fmt.Errorf("parse reply-to failed: %w", err)
	}
	parsed.Bcc = p.createBcc(envelope, parsed.To, parsed.Cc)
	if parsed.Subject, err = new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject")); err != nil {
		return zero, fmt.Errorf("decode subject failed: %w", err)
	}
	if parsed, err = p.readPart(textproto.MIMEHeader(message.Header), message.Body, parsed); err != nil {
		return zero, fmt.Errorf("read message body failed: %w", err)
	}
	return parsed, nil
}

func (p parser) parseContacts(header netmail.Header, key string) ([]Contact, error) {
	if header.Get(key) == "" {
		return nil, nil
	}
	addresses, err := header.AddressList(key)
	if err != nil {
		return nil, fmt.Errorf("parse %s header failed: %w", key, err)
	}
	contacts := make([]Contact, 0, len(addresses))
	for _, address := range addresses {
		contacts = append(contacts, Contact{Address: address.Address, Name: address.Name})
	}
	return contacts, nil
}

// createBcc returns the envelope recipients missing from the To and Cc
// headers; the composed message carries no Bcc header.
func (p parser) createBcc(envelope mail.Envelope, to, cc []Contact) []Contact {
	seen := make(map[string]struct{}, len(to)+len(cc))
	for _, contact := range to {
		seen[strings.ToLower(contact.Address)] = struct{}{}
	}
	for _, contact := range cc {
		seen[strings.ToLower(contact.Address)] = struct{}{}
	}
	var bcc []Contact
	for _, recipient := range envelope.Recipients {
		key := strings.ToLower(recipient)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		bcc = append(bcc, Contact{Address: recipient})
	}
	return bcc
}

func (p parser) readPart(header textproto.MIMEHeader, body io.Reader, parsed Message) (Message, error) {
	var zero Message
	contentType := header.Get("Content-Type")
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return zero, fmt.Errorf("parse content type failed: %w", err)
	}
	if strings.HasPrefix(mediaType, "multipart/") {
		multipartMessage, multipartErr := p.readMultipart(params["boundary"], body, parsed)
		if multipartErr != nil {
			return zero, fmt.Errorf("read %s part failed: %w", mediaType, multipartErr)
		}
		return multipartMessage, nil
	}
	content, err := p.decodeBody(header.Get("Content-Transfer-Encoding"), body)
	if err != nil {
		return zero, fmt.Errorf("decode %s body failed: %w", mediaType, err)
	}
	disposition, dispositionParams, err := p.parseDisposition(header.Get("Content-Disposition"))
	if err != nil {
		return zero, fmt.Errorf("read %s disposition failed: %w", mediaType, err)
	}
	file := File{
		Name:        dispositionParams["filename"],
		ContentType: contentType,
		ContentID:   strings.Trim(header.Get("Content-ID"), "<>"),
		Bytes:       content,
	}
	switch {
	case file.ContentID != "":
		parsed.Embeds = append(parsed.Embeds, file)
	case disposition == "attachment":
		parsed.Attachments = append(parsed.Attachments, file)
	case mediaType == "text/html":
		parsed.HTML = string(content)
	case mediaType == "text/plain":
		parsed.Text = string(content)
	default:
		return zero, fmt.Errorf("unsupported part %s", mediaType)
	}
	return parsed, nil
}

func (p parser) readMultipart(boundary string, body io.Reader, parsed Message) (Message, error) {
	var zero Message
	if boundary == "" {
		return zero, errors.New("multipart boundary is missing")
	}
	reader := multipart.NewReader(body, boundary)
	for {
		child, err := reader.NextRawPart()
		if errors.Is(err, io.EOF) {
			return parsed, nil
		}
		if err != nil {
			return zero, fmt.Errorf("read multipart part failed: %w", err)
		}
		if parsed, err = p.readPart(child.Header, child, parsed); err != nil {
			return zero, fmt.Errorf("read multipart child failed: %w", err)
		}
	}
}

func (p parser) parseDisposition(value string) (string, map[string]string, error) {
	var zero string

	if value == "" {
		return "", nil, nil
	}
	disposition, params, err := mime.ParseMediaType(value)
	if err != nil {
		return zero, nil, fmt.Errorf("parse content disposition failed: %w", err)
	}
	return disposition, params, nil
}

func (p parser) decodeBody(encoding string, body io.Reader) ([]byte, error) {
	var decoded io.Reader
	switch strings.ToLower(encoding) {
	case "quoted-printable":
		decoded = quotedprintable.NewReader(body)
	case "base64":
		decoded = base64.NewDecoder(base64.StdEncoding, body)
	default:
		decoded = body
	}
	content, err := io.ReadAll(decoded)
	if err != nil {
		return nil, fmt.Errorf("read body with transfer encoding %q failed: %w", encoding, err)
	}
	return content, nil
}
