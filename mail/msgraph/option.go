package msgraph

import (
	"net/http"
	"strings"
)

type Option func(*Driver)

func WithHTTPClient(client *http.Client) Option {
	return func(d *Driver) {
		if client != nil {
			d.client = client
		}
	}
}

// WithGraphURL changes the API root, e.g. for a national cloud.
func WithGraphURL(graphURL string) Option {
	return func(d *Driver) {
		d.graphURL = strings.TrimRight(graphURL, "/")
	}
}

// WithLoginURL changes the sign-in root, e.g. for a national cloud.
func WithLoginURL(loginURL string) Option {
	return func(d *Driver) {
		d.loginURL = strings.TrimRight(loginURL, "/")
	}
}

// WithoutSentItems keeps the message out of the Sent Items of the mailbox.
func WithoutSentItems() Option {
	return func(d *Driver) {
		d.saveToSentItems = false
	}
}
