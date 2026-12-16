package msgraph

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/daarxwalker/enjin/mail"
)

var _ mail.Driver = (*Driver)(nil)

type Driver struct {
	client          *http.Client
	token           token
	parser          parser
	tenantID        string
	clientID        string
	clientSecret    string
	graphURL        string
	loginURL        string
	mu              sync.Mutex
	saveToSentItems bool
}

// MaxRequestSize is the largest request the Driver sends, in bytes. Files grow
// by a third in it, so about 2.9 MB of them fit.
const MaxRequestSize = 4_000_000

const (
	defaultGraphURL = "https://graph.microsoft.com/v1.0"
	defaultLoginURL = "https://login.microsoftonline.com"
	graphScope      = "https://graph.microsoft.com/.default"
	requestTimeout  = 30 * time.Second
	tokenReserve    = time.Minute
	maxResponseSize = 1 << 20
)

func NewDriver(tenantID, clientID, clientSecret string, options ...Option) *Driver {
	d := &Driver{
		client:          &http.Client{Timeout: requestTimeout},
		tenantID:        tenantID,
		clientID:        clientID,
		clientSecret:    clientSecret,
		graphURL:        defaultGraphURL,
		loginURL:        defaultLoginURL,
		saveToSentItems: true,
	}
	for _, option := range options {
		option(d)
	}
	return d
}

func (d *Driver) Send(ctx context.Context, envelope mail.Envelope, raw []byte) error {
	message, err := d.parser.parse(envelope, raw)
	if err != nil {
		return fmt.Errorf("read graph message from message failed: %w", err)
	}
	payload, err := json.Marshal(emailAPIRow{Message: message, SaveToSentItems: d.saveToSentItems})
	if err != nil {
		return fmt.Errorf("encode graph message failed: %w", err)
	}
	if len(payload) > MaxRequestSize {
		return fmt.Errorf("send graph message failed: %w: %d bytes", ErrMessageTooLarge, len(payload))
	}
	accessToken, err := d.loadToken(ctx)
	if err != nil {
		return fmt.Errorf("load graph token failed: %w", err)
	}
	endpoint := d.graphURL + "/users/" + url.PathEscape(envelope.From) + "/sendMail"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create graph request failed: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)
	res, err := d.do(req)
	// An accepted message is sent even when its response breaks off; an error
	// here would make the caller send it twice.
	if res.status == http.StatusAccepted {
		return nil
	}
	if err != nil {
		return fmt.Errorf("send graph message failed: %w", err)
	}
	if res.status == http.StatusUnauthorized {
		d.forgetToken(accessToken)
	}
	return fmt.Errorf("send graph message failed: %w", d.createSendError(res))
}

func (d *Driver) loadToken(ctx context.Context) (string, error) {
	var zero string

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.token.value != "" && time.Now().Before(d.token.expiresAt) {
		return d.token.value, nil
	}
	requested, err := d.requestToken(ctx)
	if err != nil {
		return zero, fmt.Errorf("request token failed: %w", err)
	}
	d.token = requested
	return requested.value, nil
}

func (d *Driver) forgetToken(refused string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.token.value == refused {
		d.token = token{}
	}
}

func (d *Driver) requestToken(ctx context.Context) (token, error) {
	var (
		zero   token
		answer tokenAPIRow
	)
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {d.clientID},
		"client_secret": {d.clientSecret},
		"scope":         {graphScope},
	}
	endpoint := d.loginURL + "/" + url.PathEscape(d.tenantID) + "/oauth2/v2.0/token"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return zero, fmt.Errorf("create token request failed: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	requestedAt := time.Now()
	res, err := d.do(req)
	if err != nil {
		return zero, fmt.Errorf("send token request failed: %w", err)
	}
	decodeErr := json.Unmarshal(res.body, &answer)
	if res.status != http.StatusOK {
		if decodeErr != nil || answer.Error == "" {
			answer = tokenAPIRow{Error: http.StatusText(res.status), ErrorDescription: string(bytes.TrimSpace(res.body))}
		}
		return zero, &SignInError{
			Code:    answer.Error,
			Message: answer.ErrorDescription,
			Codes:   answer.ErrorCodes,
			Status:  res.status,
		}
	}
	if decodeErr != nil {
		return zero, fmt.Errorf("decode token response failed: %w", decodeErr)
	}
	if answer.AccessToken == "" {
		return zero, errors.New("token response has no access token")
	}
	lifetime := time.Duration(answer.ExpiresIn)*time.Second - tokenReserve
	return token{value: answer.AccessToken, expiresAt: requestedAt.Add(lifetime)}, nil
}

// do returns the response together with the error of reading its body, so the
// caller still learns the status.
func (d *Driver) do(req *http.Request) (received response, err error) {
	var zero response
	res, err := d.client.Do(req)
	if err != nil {
		return zero, fmt.Errorf("do request failed: %w", err)
	}
	defer func() {
		if closeErr := res.Body.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close response body failed: %w", closeErr))
		}
	}()
	received = response{header: res.Header, status: res.StatusCode}
	received.body, err = io.ReadAll(io.LimitReader(res.Body, maxResponseSize))
	if err != nil {
		return received, fmt.Errorf("read response with status %d failed: %w", res.StatusCode, err)
	}
	return received, nil
}

func (d *Driver) createSendError(res response) *SendError {
	var apiErr errorAPIRow
	if err := json.Unmarshal(res.body, &apiErr); err != nil || apiErr.Error.Code == "" {
		apiErr.Error = errorDetailAPIRow{
			Code:    http.StatusText(res.status),
			Message: string(bytes.TrimSpace(res.body)),
		}
	}
	return &SendError{
		Code:       apiErr.Error.Code,
		Message:    apiErr.Error.Message,
		Status:     res.status,
		RetryAfter: d.parseRetryAfter(res.header.Get("Retry-After")),
	}
}

func (d *Driver) parseRetryAfter(value string) time.Duration {
	if seconds, err := strconv.Atoi(value); err == nil {
		return max(0, time.Duration(seconds)*time.Second)
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(0, time.Until(date))
	}
	return 0
}
