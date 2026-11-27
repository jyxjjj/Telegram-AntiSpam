package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type recordedCall struct {
	Method  string
	Payload map[string]json.RawMessage
}

type telegramFixture struct {
	mu            sync.Mutex
	calls         []recordedCall
	memberStatus  string
	pending       bool
	nextMessageID int64
}

func workflowFixture(t *testing.T) (*application, *telegramFixture, http.Handler) {
	t.Helper()
	fixture := &telegramFixture{memberStatus: "left", pending: true, nextMessageID: 100}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fixture.mu.Lock()
		defer fixture.mu.Unlock()
		method := strings.TrimPrefix(r.URL.Path, "/")
		var payload map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		fixture.calls = append(fixture.calls, recordedCall{Method: method, Payload: payload})
		var result any = true
		switch method {
		case "getUserProfilePhotos":
			result = map[string]int{"total_count": 1}
		case "sendMessage":
			fixture.nextMessageID++
			result = map[string]int64{"message_id": fixture.nextMessageID}
		case "editMessageText":
			var id int64
			json.Unmarshal(payload["message_id"], &id)
			result = map[string]int64{"message_id": id}
		case "getChatMember":
			var userID int64
			json.Unmarshal(payload["user_id"], &userID)
			status := fixture.memberStatus
			if userID == 99 {
				status = "creator"
			}
			result = map[string]any{"status": status, "user": map[string]int64{"id": userID}}
		case "approveChatJoinRequest":
			if !fixture.pending {
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"ok":false,"error_code":400,"description":"Bad Request: HIDE_REQUESTER_MISSING"}`)
				return
			}
			fixture.memberStatus, fixture.pending = "member", false
		case "declineChatJoinRequest":
			fixture.pending = false
		case "banChatMember":
			fixture.memberStatus, fixture.pending = "kicked", false
		case "answerCallbackQuery":
		default:
			t.Errorf("unexpected Telegram method %s", method)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": result})
	}))
	t.Cleanup(server.Close)
	app := newApplication("test-token", "https://example.com", "test-secret", -100, ScoringConfig{RejectScore: 50})
	app.apiURL, app.client = server.URL+"/", server.Client()
	return app, fixture, app.routes("../Frontend/dist")
}

func performRequest(t *testing.T, handler http.Handler, method string, path string, payload any, secret string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if secret != "" {
		request.Header.Set("X-Telegram-Bot-Api-Secret-Token", secret)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func joinFixture(t *testing.T, app *application, handler http.Handler) *verificationSession {
	t.Helper()
	update := Update{UpdateID: 1, ChatJoinRequest: &ChatJoinRequest{Chat: Chat{ID: -100, Title: "A & B", Username: "test_group"},
		From: User{ID: 123, Username: "test_user", FirstName: "Test"}, UserChatID: 456, Date: 1}}
	response := performRequest(t, handler, http.MethodPost, "/webhook", update, "test-secret")
	if response.Code != http.StatusOK {
		t.Fatalf("join status %d: %s", response.Code, response.Body)
	}
	s := app.applicants[123]
	if s == nil || s.PrivateMessageID == 0 || s.GroupMessageID == 0 {
		t.Fatalf("missing join messages: %+v", s)
	}
	return s
}

func consentFixture(t *testing.T, handler http.Handler, s *verificationSession) {
	t.Helper()
	callback := &CallbackQuery{ID: "consent-query", From: User{ID: 123}, Data: "consent:" + s.Token}
	callback.Message.Chat.ID, callback.Message.MessageID = 456, s.PrivateMessageID
	response := performRequest(t, handler, http.MethodPost, "/webhook", Update{CallbackQuery: callback}, "test-secret")
	if response.Code != http.StatusOK || !s.Consented {
		t.Fatalf("consent failed: %s", response.Body)
	}
}

func completeSteps(t *testing.T, handler http.Handler, s *verificationSession) {
	t.Helper()
	for _, step := range []string{"turnstile", "telegram", "github", "fingerprint"} {
		payload := map[string]string{"step": step}
		if step == "fingerprint" {
			payload["fingerprint"] = strings.Repeat("ab", 32)
		}
		response := performRequest(t, handler, http.MethodPost, "/api/verification/"+s.Token+"/step", payload, "")
		if response.Code != http.StatusOK {
			t.Fatalf("step %s: %d %s", step, response.Code, response.Body)
		}
	}
}

func solveSession(s *verificationSession) string {
	for nonce := uint64(0); ; nonce++ {
		candidate := strconv.FormatUint(nonce, 10)
		if validProof(s.Challenge, s.Fingerprint, candidate, s.Difficulty) {
			return candidate
		}
	}
}

func (f *telegramFixture) count(method string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	count := 0
	for _, call := range f.calls {
		if call.Method == method {
			count++
		}
	}
	return count
}

func TestJoinConsentAndApprovalWorkflow(t *testing.T) {
	app, fixture, handler := workflowFixture(t)
	unauthorized := performRequest(t, handler, http.MethodPost, "/webhook", Update{}, "")
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unsigned webhook status %d", unauthorized.Code)
	}
	s := joinFixture(t, app, handler)
	if fixture.count("sendMessage") != 2 {
		t.Fatal("expected private and group messages")
	}
	endpoint := "/api/verification/" + s.Token + "/step"
	response := performRequest(t, handler, http.MethodPost, endpoint, map[string]string{"step": "turnstile"}, "")
	if response.Code != http.StatusConflict {
		t.Fatal("verification accepted before consent")
	}
	consentFixture(t, handler, s)
	response = performRequest(t, handler, http.MethodPost, endpoint, map[string]string{"step": "github"}, "")
	if response.Code != http.StatusConflict {
		t.Fatal("verification accepted a skipped step")
	}
	completeSteps(t, handler, s)
	response = performRequest(t, handler, http.MethodPost, endpoint, map[string]string{"step": "pow", "nonce": "invalid"}, "")
	if response.Code != http.StatusBadRequest || fixture.count("approveChatJoinRequest") != 0 {
		t.Fatal("invalid PoW approved")
	}
	nonce := solveSession(s)
	response = performRequest(t, handler, http.MethodPost, endpoint, map[string]string{"step": "pow", "nonce": nonce}, "")
	if response.Code != http.StatusOK || s.Status != "done" || fixture.count("approveChatJoinRequest") != 1 {
		t.Fatalf("approval failed: %d %s", response.Code, response.Body)
	}
	response = performRequest(t, handler, http.MethodPost, endpoint, map[string]string{"step": "pow", "nonce": nonce}, "")
	if response.Code != http.StatusOK || fixture.count("approveChatJoinRequest") != 1 {
		t.Fatal("completed verification repeated approval")
	}
	fixture.mu.Lock()
	defer fixture.mu.Unlock()
	var sawConsent, sawVerification, sawUID bool
	for _, call := range fixture.calls {
		body, _ := json.Marshal(call.Payload)
		text := string(body)
		if strings.Contains(text, "consent:") {
			sawConsent = true
		}
		if strings.Contains(text, "/verify?session=") {
			sawVerification = true
		}
		if strings.Contains(text, "tg://user?id=123") {
			sawUID = true
		}
	}
	if !sawConsent || !sawVerification || !sawUID {
		t.Fatal("missing consent, verification URL or UID link")
	}
}

func TestAdministratorModeration(t *testing.T) {
	for _, action := range []string{"reject", "ban"} {
		t.Run(action, func(t *testing.T) {
			app, fixture, handler := workflowFixture(t)
			s := joinFixture(t, app, handler)
			callback := &CallbackQuery{ID: "moderation-query", From: User{ID: 123}, Data: action + ":" + s.Token}
			callback.Message.Chat.ID, callback.Message.MessageID = -100, s.GroupMessageID
			performRequest(t, handler, http.MethodPost, "/webhook", Update{CallbackQuery: callback}, "test-secret")
			if s.Status != "pending" {
				t.Fatal("non-admin moderated request")
			}
			callback.From.ID = 99
			performRequest(t, handler, http.MethodPost, "/webhook", Update{CallbackQuery: callback}, "test-secret")
			wantStatus, method := "rejected", "declineChatJoinRequest"
			if action == "ban" {
				wantStatus, method = "banned", "banChatMember"
			}
			if s.Status != wantStatus || fixture.count(method) != 1 {
				t.Fatalf("moderation failed: %+v", s)
			}
			fixture.mu.Lock()
			defer fixture.mu.Unlock()
			last := fixture.calls[len(fixture.calls)-1]
			var text string
			json.Unmarshal(last.Payload["text"], &text)
			if !strings.Contains(text, `href="tg://user?id=123">123</a>`) || !strings.Contains(text, `href="tg://user?id=99">99</a>`) {
				t.Fatalf("incorrect actor links: %s", text)
			}
		})
	}
}

func TestExternalBanStopsVerification(t *testing.T) {
	app, fixture, handler := workflowFixture(t)
	s := joinFixture(t, app, handler)
	consentFixture(t, handler, s)
	update := &ChatMemberUpdated{Chat: Chat{ID: -100}, From: User{ID: 99}, NewChatMember: ChatMember{Status: "kicked", User: User{ID: 123}}}
	performRequest(t, handler, http.MethodPost, "/webhook", Update{ChatMember: update}, "test-secret")
	response := performRequest(t, handler, http.MethodPost, "/api/verification/"+s.Token+"/step", map[string]string{"step": "turnstile"}, "")
	if response.Code != http.StatusOK || s.Status != "banned" || fixture.count("approveChatJoinRequest") != 0 {
		t.Fatal("external ban was ignored")
	}
}

func TestWithdrawnOrExternallyRejectedRequest(t *testing.T) {
	app, fixture, handler := workflowFixture(t)
	s := joinFixture(t, app, handler)
	consentFixture(t, handler, s)
	completeSteps(t, handler, s)
	fixture.mu.Lock()
	fixture.pending = false
	fixture.mu.Unlock()
	response := performRequest(t, handler, http.MethodPost, "/api/verification/"+s.Token+"/step", map[string]string{"step": "pow", "nonce": solveSession(s)}, "")
	if response.Code != http.StatusOK || s.Status != "rejected" {
		t.Fatalf("missing request result: %s", response.Body)
	}
}

func TestAutomaticBIORejection(t *testing.T) {
	app, fixture, handler := workflowFixture(t)
	if err := json.Unmarshal([]byte(`{"reject_score":50,"bio_keywords":[{"text":"test spam","score":60}]}`), &app.config); err != nil {
		t.Fatal(err)
	}
	bio := "TEST SPAM"
	request := &ChatJoinRequest{Chat: Chat{ID: -100, Title: "Test"}, From: User{ID: 123, FirstName: "Test"}, UserChatID: 456, Bio: &bio}
	performRequest(t, handler, http.MethodPost, "/webhook", Update{ChatJoinRequest: request}, "test-secret")
	if app.applicants[123].Status != "rejected" || fixture.count("declineChatJoinRequest") != 1 {
		t.Fatal("BIO rule did not reject")
	}
}

func TestUnknownSession(t *testing.T) {
	_, _, handler := workflowFixture(t)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		path := "/api/verification/unknown"
		if method == http.MethodPost {
			path += "/step"
		}
		response := performRequest(t, handler, method, path, map[string]string{"step": "turnstile"}, "")
		if response.Code != http.StatusNotFound {
			t.Fatalf("%s unknown session = %d", method, response.Code)
		}
	}
}

func TestInvalidFingerprintAndNewApplication(t *testing.T) {
	app, _, handler := workflowFixture(t)
	s := joinFixture(t, app, handler)
	consentFixture(t, handler, s)
	for _, step := range []string{"turnstile", "telegram", "github"} {
		response := performRequest(t, handler, http.MethodPost, "/api/verification/"+s.Token+"/step", map[string]string{"step": step}, "")
		if response.Code != http.StatusOK {
			t.Fatal(response.Body.String())
		}
	}
	response := performRequest(t, handler, http.MethodPost, "/api/verification/"+s.Token+"/step", map[string]string{"step": "fingerprint", "fingerprint": "invalid"}, "")
	if response.Code != http.StatusBadRequest || s.Step != 3 {
		t.Fatal("invalid fingerprint accepted")
	}
	replacement := joinFixture(t, app, handler)
	if replacement.Token == s.Token || s.Status != "expired" {
		t.Fatal("new request did not replace old verification link")
	}
}

func TestProofBindsBrowserAndChallenge(t *testing.T) {
	s := &verificationSession{Challenge: "test", Fingerprint: strings.Repeat("ab", 32), Difficulty: 16}
	nonce := solveSession(s)
	if !validProof(s.Challenge, s.Fingerprint, nonce, s.Difficulty) {
		t.Fatal("generated proof rejected")
	}
	if validProof(s.Challenge+"changed", s.Fingerprint, nonce, s.Difficulty) || validProof(s.Challenge, "changed", nonce, s.Difficulty) {
		t.Fatal("proof accepted another challenge or browser")
	}
	t.Log(fmt.Sprintf("proof nonce %s", nonce))
}
