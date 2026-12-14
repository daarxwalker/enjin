package minio

import (
	"fmt"

	miniosdk "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type ConnectOption func(*connectOptions)

type connectOptions struct {
	useTLS bool
}

func Connect(
	endpoint, accessKey, secretKey string,
	options ...ConnectOption,
) (*miniosdk.Client, error) {
	opts := &connectOptions{}
	for _, opt := range options {
		opt(opts)
	}
	client, err := miniosdk.New(endpoint, &miniosdk.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: opts.useTLS,
	})
	if err != nil {
		return nil, fmt.Errorf("connect minio to %s failed: %w", endpoint, err)
	}
	return client, nil
}

// WithTLS talks to the store over HTTPS. Without it the client sends files in
// plain HTTP, which a hosted store (DigitalOcean Spaces, AWS S3) must never get.
func WithTLS(use bool) ConnectOption {
	return func(opts *connectOptions) {
		opts.useTLS = use
	}
}
