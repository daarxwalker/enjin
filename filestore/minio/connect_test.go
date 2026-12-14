package minio

import "testing"

func TestConnectScheme(t *testing.T) {
	cases := []struct {
		name    string
		options []ConnectOption
		want    string
	}{
		{name: "plain by default", want: "http"},
		{name: "tls", options: []ConnectOption{WithTLS(true)}, want: "https"},
		{name: "tls off", options: []ConnectOption{WithTLS(false)}, want: "http"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client, err := Connect("fra1.digitaloceanspaces.com", "key", "secret", tc.options...)
			if err != nil {
				t.Fatalf("connect failed: %v", err)
			}
			if got := client.EndpointURL().Scheme; got != tc.want {
				t.Fatalf("scheme = %q, want %q", got, tc.want)
			}
		})
	}
}
