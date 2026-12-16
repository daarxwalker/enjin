package msgraph_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/daarxwalker/enjin/mail"
	"github.com/daarxwalker/enjin/mail/msgraph"

	"github.com/stretchr/testify/require"
)

const (
	tokenPath = "/tenant/oauth2/v2.0/token"
	sendPath  = "/users/info@example.com/sendMail"
)

type answer struct {
	header map[string]string
	body   string
	status int
}

type graphTestServer struct {
	t             *testing.T
	server        *httptest.Server
	tokenForm     map[string][]string
	payload       map[string]any
	authorization string
	tokenAnswer   answer
	sendAnswer    answer
	tokenRequests int
	sendRequests  int
	mu            sync.Mutex
}

func TestDriverSend(t *testing.T) {
	t.Run("sends every part of the message", func(t *testing.T) {
		srv := newGraphTestServer(t)
		err := srv.newManager().Send(
			t.Context(),
			mail.Message{
				From:        "Příklad <info@example.com>",
				To:          []string{"Jan Novák <to@example.com>"},
				Cc:          []string{"cc@example.com"},
				Bcc:         []string{"bcc@example.com", "TO@example.com"},
				ReplyTo:     []string{"a@example.com", "b@example.com"},
				Subject:     "Žluťoučký kůň",
				HTML:        `<p>Ahoj <img src="cid:logo"></p>`,
				Text:        "Ahoj",
				Embeds:      []mail.File{{Name: "logo", ContentType: "image/png", Bytes: []byte("png")}},
				Attachments: []mail.File{{Name: "závada.pdf", ContentType: "application/pdf", Bytes: []byte("%PDF-1.7")}},
			},
		)
		require.NoError(t, err)
		srv.mu.Lock()
		defer srv.mu.Unlock()
		require.Equal(
			t,
			map[string][]string{
				"grant_type":    {"client_credentials"},
				"client_id":     {"client"},
				"client_secret": {"secret"},
				"scope":         {"https://graph.microsoft.com/.default"},
			},
			srv.tokenForm,
		)
		require.Equal(t, "Bearer access", srv.authorization)
		require.Equal(
			t,
			map[string]any{
				"saveToSentItems": true,
				"message": map[string]any{
					"from":          recipient("info@example.com", "Příklad"),
					"subject":       "Žluťoučký kůň",
					"body":          map[string]any{"contentType": "HTML", "content": `<p>Ahoj <img src="cid:logo"></p>`},
					"toRecipients":  []any{recipient("to@example.com", "Jan Novák")},
					"ccRecipients":  []any{recipient("cc@example.com", "")},
					"bccRecipients": []any{recipient("bcc@example.com", "")},
					"replyTo":       []any{recipient("a@example.com", ""), recipient("b@example.com", "")},
					"attachments": []any{
						map[string]any{
							"@odata.type":  "#microsoft.graph.fileAttachment",
							"name":         "logo",
							"contentType":  "image/png",
							"contentId":    "logo",
							"contentBytes": "cG5n",
							"isInline":     true,
						},
						map[string]any{
							"@odata.type":  "#microsoft.graph.fileAttachment",
							"name":         "závada.pdf",
							"contentType":  "application/pdf",
							"contentBytes": "JVBERi0xLjc=",
						},
					},
				},
			},
			srv.payload,
		)
	})

	t.Run("sends a text only message and skips sent items", func(t *testing.T) {
		srv := newGraphTestServer(t)
		require.NoError(t, srv.newManager(msgraph.WithoutSentItems()).Send(t.Context(), newTextMessage()))
		srv.mu.Lock()
		defer srv.mu.Unlock()
		require.Equal(t, false, srv.payload["saveToSentItems"])
		message, ok := srv.payload["message"].(map[string]any)
		require.True(t, ok)
		require.Equal(t, map[string]any{"contentType": "Text", "content": "body"}, message["body"])
		require.NotContains(t, message, "attachments")
		require.NotContains(t, message, "replyTo")
	})

	t.Run("refuses a message over the limit before sending", func(t *testing.T) {
		srv := newGraphTestServer(t)
		message := newTextMessage()
		message.Attachments = []mail.File{
			{Name: "a.bin", Bytes: make([]byte, 1_600_000)},
			{Name: "b.bin", Bytes: make([]byte, 1_600_000)},
		}
		require.ErrorIs(t, srv.newManager().Send(t.Context(), message), msgraph.ErrMessageTooLarge)
		srv.mu.Lock()
		defer srv.mu.Unlock()
		require.Zero(t, srv.tokenRequests)
		require.Zero(t, srv.sendRequests)
	})
}

func TestDriverToken(t *testing.T) {
	t.Run("is reused until it expires", func(t *testing.T) {
		srv := newGraphTestServer(t)
		manager := srv.newManager()
		require.NoError(t, manager.Send(t.Context(), newTextMessage()))
		require.NoError(t, manager.Send(t.Context(), newTextMessage()))
		require.Equal(t, 1, srv.countTokenRequests())
	})

	t.Run("is requested again shortly before it expires", func(t *testing.T) {
		srv := newGraphTestServer(t)
		srv.tokenAnswer.body = `{"access_token":"access","expires_in":30}`
		manager := srv.newManager()
		require.NoError(t, manager.Send(t.Context(), newTextMessage()))
		require.NoError(t, manager.Send(t.Context(), newTextMessage()))
		require.Equal(t, 2, srv.countTokenRequests())
	})

	t.Run("is forgotten when graph refuses it", func(t *testing.T) {
		srv := newGraphTestServer(t)
		srv.sendAnswer = answer{status: http.StatusUnauthorized, body: `{"error":{"code":"InvalidAuthenticationToken"}}`}
		manager := srv.newManager()
		require.Error(t, manager.Send(t.Context(), newTextMessage()))
		require.Error(t, manager.Send(t.Context(), newTextMessage()))
		require.Equal(t, 2, srv.countTokenRequests())
	})

	t.Run("refusal carries the sign-in codes", func(t *testing.T) {
		srv := newGraphTestServer(t)
		srv.tokenAnswer = answer{
			status: http.StatusUnauthorized,
			body:   `{"error":"invalid_client","error_description":"AADSTS7000222: expired","error_codes":[7000222]}`,
		}
		var signInErr *msgraph.SignInError
		require.ErrorAs(t, srv.newManager().Send(t.Context(), newTextMessage()), &signInErr)
		require.Equal(
			t,
			msgraph.SignInError{
				Code:    "invalid_client",
				Message: "AADSTS7000222: expired",
				Codes:   []int{7000222},
				Status:  http.StatusUnauthorized,
			},
			*signInErr,
		)
		srv.mu.Lock()
		defer srv.mu.Unlock()
		require.Zero(t, srv.sendRequests)
	})

	t.Run("response without a token is an error", func(t *testing.T) {
		srv := newGraphTestServer(t)
		srv.tokenAnswer.body = `{}`
		require.ErrorContains(t, srv.newManager().Send(t.Context(), newTextMessage()), "no access token")
	})
}

func TestDriverSendError(t *testing.T) {
	for name, test := range map[string]struct {
		answer   answer
		expected msgraph.SendError
	}{
		"forbidden mailbox": {
			answer:   answer{status: http.StatusForbidden, body: `{"error":{"code":"ErrorAccessDenied","message":"Access is denied."}}`},
			expected: msgraph.SendError{Status: http.StatusForbidden, Code: "ErrorAccessDenied", Message: "Access is denied."},
		},
		"unknown mailbox": {
			answer:   answer{status: http.StatusNotFound, body: `{"error":{"code":"ErrorInvalidUser","message":"not found"}}`},
			expected: msgraph.SendError{Status: http.StatusNotFound, Code: "ErrorInvalidUser", Message: "not found"},
		},
		"throttled": {
			answer: answer{
				status: http.StatusTooManyRequests,
				body:   `{"error":{"code":"ApplicationThrottled","message":"slow down"}}`,
				header: map[string]string{"Retry-After": "12"},
			},
			expected: msgraph.SendError{
				Status:     http.StatusTooManyRequests,
				Code:       "ApplicationThrottled",
				Message:    "slow down",
				RetryAfter: 12 * time.Second,
			},
		},
		"body is not json": {
			answer:   answer{status: http.StatusBadGateway, body: "upstream failed\n"},
			expected: msgraph.SendError{Status: http.StatusBadGateway, Code: "Bad Gateway", Message: "upstream failed"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			srv := newGraphTestServer(t)
			srv.sendAnswer = test.answer
			var sendErr *msgraph.SendError
			require.ErrorAs(t, srv.newManager().Send(t.Context(), newTextMessage()), &sendErr)
			require.Equal(t, test.expected, *sendErr)
		})
	}
}

func newTextMessage() mail.Message {
	return mail.Message{From: "info@example.com", To: []string{"to@example.com"}, Subject: "Hi", Text: "body"}
}

func recipient(address, name string) map[string]any {
	emailAddress := map[string]any{"address": address}
	if name != "" {
		emailAddress["name"] = name
	}
	return map[string]any{"emailAddress": emailAddress}
}

func newGraphTestServer(t *testing.T) *graphTestServer {
	t.Helper()
	srv := &graphTestServer{
		t:           t,
		tokenAnswer: answer{status: http.StatusOK, body: `{"access_token":"access","expires_in":3599}`},
		sendAnswer:  answer{status: http.StatusAccepted},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+tokenPath, srv.handleToken)
	mux.HandleFunc("POST "+sendPath, srv.handleSend)
	srv.server = httptest.NewServer(mux)
	t.Cleanup(srv.server.Close)
	return srv
}

func (s *graphTestServer) newManager(options ...msgraph.Option) *mail.Manager {
	options = append(options, msgraph.WithLoginURL(s.server.URL+"/"), msgraph.WithGraphURL(s.server.URL+"/"))
	return mail.NewManager(msgraph.NewDriver("tenant", "client", "secret", options...))
}

func (s *graphTestServer) countTokenRequests() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tokenRequests
}

func (s *graphTestServer) handleToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokenRequests++
	s.tokenForm = r.PostForm
	s.write(w, s.tokenAnswer)
}

func (s *graphTestServer) handleSend(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var payload map[string]any
	if err = json.Unmarshal(body, &payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sendRequests++
	s.authorization = r.Header.Get("Authorization")
	s.payload = payload
	s.write(w, s.sendAnswer)
}

func (s *graphTestServer) write(w http.ResponseWriter, sent answer) {
	for key, value := range sent.header {
		w.Header().Set(key, value)
	}
	w.WriteHeader(sent.status)
	if _, err := io.WriteString(w, sent.body); err != nil {
		s.t.Errorf("write graph test response failed: %v", err)
	}
}
