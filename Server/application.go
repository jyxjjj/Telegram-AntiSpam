package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

var verificationSteps = []string{"turnstile", "telegram", "github", "fingerprint", "pow"}

type verificationSession struct {
	Token            string
	Request          *ChatJoinRequest
	Values           MessageValues
	Risk             RiskScore
	Status           string
	Consented        bool
	Step             int
	Challenge        string
	Difficulty       int
	Fingerprint      string
	PrivateMessageID int64
	GroupMessageID   int64
}

type application struct {
	mu         sync.Mutex
	sessions   map[string]*verificationSession
	applicants map[int64]*verificationSession
	client     *http.Client
	apiURL     string
	publicURL  string
	secret     string
	chatID     int64
	config     ScoringConfig
}

func newApplication(token string, publicURL string, secret string, chatID int64, config ScoringConfig) *application {
	return &application{
		sessions: make(map[string]*verificationSession), applicants: make(map[int64]*verificationSession),
		client: &http.Client{Timeout: 30 * time.Second}, apiURL: "https://api.telegram.org/bot" + token + "/",
		publicURL: strings.TrimRight(publicURL, "/"), secret: secret, chatID: chatID, config: config,
	}
}

func (a *application) routes(frontendDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /webhook", a.receiveWebhook)
	mux.HandleFunc("GET /api/verification/{token}", a.getVerification)
	mux.HandleFunc("POST /api/verification/{token}/step", a.verifyStep)
	mux.Handle("GET /assets/", http.FileServer(http.Dir(frontendDir)))
	for _, route := range []string{"GET /{$}", "GET /verify", "GET /policies"} {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, filepath.Join(frontendDir, "index.html"))
		})
	}
	return mux
}

func (a *application) call(ctx context.Context, method string, payload any, result any) error {
	return telegramRequest(ctx, a.client, a.apiURL+method, payload, result, 1)
}

func (a *application) message(ctx context.Context, s *verificationSession, group bool, template string, keyboard *InlineKeyboardMarkup) error {
	chatID, messageID := s.Request.UserChatID, s.PrivateMessageID
	if group {
		chatID, messageID = s.Request.Chat.ID, s.GroupMessageID
	}
	method := "sendMessage"
	if messageID != 0 {
		method = "editMessageText"
	}
	if keyboard == nil {
		keyboard = &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{}}
	}
	id, err := sendOrEditMessage(ctx, a.client, a.apiURL+method, TelegramMessage{
		ChatID: chatID, MessageID: messageID, Text: renderMessage(template, s.Values), ReplyMarkup: keyboard,
	})
	if err != nil {
		return err
	}
	if group {
		s.GroupMessageID = id
	} else {
		s.PrivateMessageID = id
	}
	return nil
}

func (a *application) notify(ctx context.Context, s *verificationSession, privateTemplate string, groupTemplate string) {
	for _, notification := range []struct {
		group    bool
		template string
	}{{false, privateTemplate}, {true, groupTemplate}} {
		if notification.template == "" {
			continue
		}
		if err := a.message(ctx, s, notification.group, notification.template, nil); err != nil {
			logrus.WithError(err).WithField("user_id", s.Request.From.ID).Error("notification failed after retries")
		}
	}
}

func (a *application) receiveWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-Telegram-Bot-Api-Secret-Token") != a.secret {
		http.Error(w, "invalid webhook secret", http.StatusUnauthorized)
		return
	}
	var raw json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		http.Error(w, "invalid update JSON", http.StatusBadRequest)
		return
	}
	var update Update
	if err := json.Unmarshal(raw, &update); err != nil {
		http.Error(w, "invalid update", http.StatusBadRequest)
		return
	}
	logrus.WithFields(logrus.Fields{"update_id": update.UpdateID, "update": raw}).Info("update received")
	a.mu.Lock()
	defer a.mu.Unlock()
	var err error
	switch {
	case update.ChatJoinRequest != nil && update.ChatJoinRequest.Chat.ID == a.chatID:
		err = a.handleJoinRequest(r.Context(), update.ChatJoinRequest)
	case update.CallbackQuery != nil:
		err = a.handleCallback(r.Context(), update.CallbackQuery)
	case update.ChatMember != nil && update.ChatMember.Chat.ID == a.chatID:
		a.handleMemberUpdate(r.Context(), update.ChatMember)
	}
	if err != nil {
		logrus.WithError(err).WithField("update_id", update.UpdateID).Error("update processing failed")
	}
	w.WriteHeader(http.StatusOK)
}

func (a *application) handleJoinRequest(ctx context.Context, request *ChatJoinRequest) error {
	if previous := a.applicants[request.From.ID]; previous != nil && previous.Status == "pending" {
		previous.Status = "expired"
	}
	groupLink := ""
	if request.Chat.Username != "" {
		groupLink = "https://t.me/" + request.Chat.Username
	}
	s := &verificationSession{
		Token: rand.Text(), Request: request, Status: "pending", Challenge: rand.Text(), Difficulty: 16,
		Values: MessageValues{UserID: request.From.ID, ApplicantID: request.From.ID, GroupName: request.Chat.Title,
			GroupLink: groupLink, PoliciesURL: a.publicURL + "/policies"},
	}
	a.sessions[s.Token], a.applicants[request.From.ID] = s, s
	var photos struct {
		TotalCount int `json:"total_count"`
	}
	var hasAvatar *bool
	if err := a.call(ctx, "getUserProfilePhotos", map[string]any{"user_id": request.From.ID, "limit": 1}, &photos); err != nil {
		logrus.WithError(err).WithField("user_id", request.From.ID).Error("avatar lookup failed")
	} else {
		present := photos.TotalCount > 0
		hasAvatar = &present
	}
	s.Risk = scoreApplicant(request, hasAvatar, a.config)
	s.Values.Score, s.Values.AISuggestion = s.Risk.Score, s.Risk.Suggestion+"（测试）"
	logrus.WithFields(logrus.Fields{"user_id": request.From.ID, "risk": s.Risk}).Info("applicant scored")
	if s.Risk.Score >= a.config.RejectScore {
		if err := a.message(ctx, s, false, ruleRejectedMessage, nil); err != nil {
			logrus.WithError(err).Error("private rejection notification failed")
		}
		if err := a.call(ctx, "declineChatJoinRequest", map[string]any{"chat_id": a.chatID, "user_id": request.From.ID}, nil); err != nil {
			return err
		}
		s.Status = "rejected"
		return a.message(ctx, s, true, groupRuleRejectedMessage, nil)
	}
	privateErr := a.message(ctx, s, false, consentMessage, consentKeyboard("consent:"+s.Token))
	groupErr := a.message(ctx, s, true, groupReviewMessage, moderationKeyboard("ban:"+s.Token, "reject:"+s.Token))
	return errors.Join(privateErr, groupErr)
}

func (a *application) handleCallback(ctx context.Context, callback *CallbackQuery) error {
	action, token, ok := strings.Cut(callback.Data, ":")
	s := a.sessions[token]
	if !ok || s == nil {
		return a.answerCallback(ctx, callback.ID, "申请已失效，请重新申请")
	}
	if s.Status != "pending" {
		return a.answerCallback(ctx, callback.ID, "该申请已处理")
	}
	if action == "consent" {
		if callback.From.ID != s.Request.From.ID || callback.Message.Chat.ID != s.Request.UserChatID {
			return a.answerCallback(ctx, callback.ID, "请使用申请入群的账号操作")
		}
		if err := a.answerCallback(ctx, callback.ID, "已同意隐私政策"); err != nil {
			logrus.WithError(err).Error("callback answer failed")
		}
		if s.Consented {
			return nil
		}
		if err := a.message(ctx, s, false, verificationMessage, verificationKeyboard(a.publicURL+"/verify?session="+s.Token)); err != nil {
			return err
		}
		s.Consented = true
		return nil
	}
	if (action != "ban" && action != "reject") || callback.Message.Chat.ID != a.chatID {
		return a.answerCallback(ctx, callback.ID, "无效操作")
	}
	var member ChatMember
	if err := a.call(ctx, "getChatMember", map[string]any{"chat_id": a.chatID, "user_id": callback.From.ID}, &member); err != nil {
		return err
	}
	if member.Status != "creator" && (member.Status != "administrator" ||
		(action == "ban" && !member.CanRestrictMembers) || (action == "reject" && !member.CanInviteUsers)) {
		return a.answerCallback(ctx, callback.ID, "您没有执行此操作的管理员权限")
	}
	if err := a.answerCallback(ctx, callback.ID, "正在处理"); err != nil {
		logrus.WithError(err).Error("callback answer failed")
	}
	method, status, privateTemplate, groupTemplate := "declineChatJoinRequest", "rejected", rejectedMessage, groupAdminRejectedMessage
	if action == "ban" {
		method, status, privateTemplate, groupTemplate = "banChatMember", "banned", bannedMessage, groupAdminBannedMessage
	}
	if err := a.call(ctx, method, map[string]any{"chat_id": a.chatID, "user_id": s.Request.From.ID}, nil); err != nil {
		return err
	}
	s.Status, s.Values.UserID = status, callback.From.ID
	a.notify(ctx, s, privateTemplate, groupTemplate)
	return nil
}

func (a *application) answerCallback(ctx context.Context, id string, text string) error {
	return a.call(ctx, "answerCallbackQuery", map[string]any{"callback_query_id": id, "text": text}, nil)
}

func (a *application) handleMemberUpdate(ctx context.Context, update *ChatMemberUpdated) {
	s := a.applicants[update.NewChatMember.User.ID]
	if s == nil || s.Status != "pending" {
		return
	}
	switch update.NewChatMember.Status {
	case "kicked":
		s.Status, s.Values.UserID = "banned", update.From.ID
		a.notify(ctx, s, bannedMessage, groupAdminBannedMessage)
	case "member", "administrator", "creator":
		s.Status = "done"
		a.notify(ctx, s, externallyApprovedMessage, groupExternallyApprovedMessage)
	}
}

func (a *application) getVerification(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[r.PathValue("token")]
	if s == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "验证链接已失效，请重新申请入群"})
		return
	}
	if s.Status == "pending" {
		var member ChatMember
		if err := a.call(r.Context(), "getChatMember", map[string]any{"chat_id": a.chatID, "user_id": s.Request.From.ID}, &member); err != nil {
			logrus.WithError(err).Error("membership lookup failed")
		} else if member.Status == "kicked" {
			s.Status = "banned"
			a.notify(r.Context(), s, bannedMessage, "")
		} else if member.Status == "member" || member.Status == "administrator" || member.Status == "creator" {
			s.Status = "done"
			a.notify(r.Context(), s, externallyApprovedMessage, groupExternallyApprovedMessage)
		}
	}
	writeJSON(w, http.StatusOK, sessionResponse(s))
}

func sessionResponse(s *verificationSession) map[string]any {
	nextStep := "done"
	if s.Step < len(verificationSteps) {
		nextStep = verificationSteps[s.Step]
	}
	return map[string]any{"status": s.Status, "consented": s.Consented, "step": nextStep,
		"user_id": strconv.FormatInt(s.Request.From.ID, 10), "group_name": s.Request.Chat.Title,
		"score": s.Risk.Score, "challenge": s.Challenge, "difficulty": s.Difficulty, "fingerprint": s.Fingerprint, "simulated_oauth": true}
}

func (a *application) verifyStep(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Step        string `json:"step"`
		Fingerprint string `json:"fingerprint"`
		Nonce       string `json:"nonce"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "验证参数格式错误"})
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.sessions[r.PathValue("token")]
	if s == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "验证链接已失效，请重新申请入群"})
		return
	}
	if s.Status != "pending" {
		writeJSON(w, http.StatusOK, sessionResponse(s))
		return
	}
	if !s.Consented || s.Step >= len(verificationSteps) || verificationSteps[s.Step] != input.Step {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "请先同意隐私政策，并按顺序完成验证"})
		return
	}
	if input.Step == "fingerprint" {
		fingerprint, err := hex.DecodeString(input.Fingerprint)
		if err != nil || len(fingerprint) != sha256.Size {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "浏览器检查结果无效"})
			return
		}
		s.Fingerprint = input.Fingerprint
	}
	if input.Step == "pow" {
		if _, err := strconv.ParseUint(input.Nonce, 10, 64); err != nil || !validProof(s.Challenge, s.Fingerprint, input.Nonce, s.Difficulty) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "工作量证明校验失败"})
			return
		}
		err := a.call(r.Context(), "approveChatJoinRequest", map[string]any{"chat_id": a.chatID, "user_id": s.Request.From.ID}, nil)
		if err != nil {
			var apiError *TelegramError
			if errors.As(err, &apiError) && apiError.Code == 400 &&
				(strings.Contains(apiError.Description, "HIDE_REQUESTER_MISSING") || strings.Contains(apiError.Description, "USER_ALREADY_PARTICIPANT")) {
				var member ChatMember
				if lookupErr := a.call(r.Context(), "getChatMember", map[string]any{"chat_id": a.chatID, "user_id": s.Request.From.ID}, &member); lookupErr != nil {
					writeJSON(w, http.StatusBadGateway, map[string]string{"error": "读取入群结果失败，请重试"})
					return
				}
				switch member.Status {
				case "kicked":
					s.Status = "banned"
					a.notify(r.Context(), s, bannedMessage, "")
				case "member", "administrator", "creator":
					s.Status = "done"
					a.notify(r.Context(), s, externallyApprovedMessage, groupExternallyApprovedMessage)
				default:
					s.Status = "rejected"
					a.notify(r.Context(), s, requestUnavailableMessage, groupUnavailableMessage)
				}
				writeJSON(w, http.StatusOK, sessionResponse(s))
				return
			}
			logrus.WithError(err).Error("join approval failed")
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "批准入群失败，请重试"})
			return
		}
		s.Status = "done"
		a.notify(r.Context(), s, completedMessage, groupCompletedMessage)
	}
	s.Step++
	writeJSON(w, http.StatusOK, sessionResponse(s))
}

func validProof(challenge string, fingerprint string, nonce string, difficulty int) bool {
	hash := sha256.Sum256([]byte(challenge + ":" + fingerprint + ":" + nonce))
	for bit := 0; bit < difficulty; bit++ {
		if hash[bit/8]&(1<<uint(7-bit%8)) != 0 {
			return false
		}
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		logrus.WithError(err).Error("JSON response failed")
	}
}
