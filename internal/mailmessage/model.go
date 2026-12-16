package mailmessage

type Message struct {
	From        Contact
	ReplyTo     []Contact
	To          []Contact
	Cc          []Contact
	Bcc         []Contact
	Subject     string
	HTML        string
	Text        string
	Embeds      []File
	Attachments []File
}

type Contact struct {
	Address string
	Name    string
}

type File struct {
	Name        string
	ContentType string
	ContentID   string
	Bytes       []byte
}
