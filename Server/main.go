package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strconv"

	"github.com/sirupsen/logrus"
)

type User struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	IsPremium bool   `json:"is_premium"`
}

type Chat struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Username string `json:"username"`
}

type ChatJoinRequest struct {
	Chat       Chat    `json:"chat"`
	From       User    `json:"from"`
	UserChatID int64   `json:"user_chat_id"`
	Date       int64   `json:"date"`
	Bio        *string `json:"bio"`
}

type CallbackQuery struct {
	ID      string `json:"id"`
	From    User   `json:"from"`
	Data    string `json:"data"`
	Message struct {
		MessageID int64 `json:"message_id"`
		Chat      Chat  `json:"chat"`
	} `json:"message"`
}

type ChatMember struct {
	Status             string `json:"status"`
	User               User   `json:"user"`
	CanRestrictMembers bool   `json:"can_restrict_members"`
	CanInviteUsers     bool   `json:"can_invite_users"`
}

type ChatMemberUpdated struct {
	Chat          Chat       `json:"chat"`
	From          User       `json:"from"`
	NewChatMember ChatMember `json:"new_chat_member"`
}

type Update struct {
	UpdateID        int64              `json:"update_id"`
	ChatJoinRequest *ChatJoinRequest   `json:"chat_join_request"`
	CallbackQuery   *CallbackQuery     `json:"callback_query"`
	ChatMember      *ChatMemberUpdated `json:"chat_member"`
}

func main() {
	logrus.SetFormatter(&logrus.JSONFormatter{TimestampFormat: "2006-01-02 15:04:05"})
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	publicURL := os.Getenv("PUBLIC_URL")
	secret := os.Getenv("WEBHOOK_SECRET")
	chatID, err := strconv.ParseInt(os.Getenv("TEST_CHAT_ID"), 10, 64)
	if err != nil || token == "" || secret == "" {
		logrus.Fatal("TELEGRAM_BOT_TOKEN, WEBHOOK_SECRET and TEST_CHAT_ID are required")
	}
	parsedURL, err := url.Parse(publicURL)
	if err != nil || parsedURL.Scheme != "https" || parsedURL.Host == "" {
		logrus.Fatal("PUBLIC_URL must be an HTTPS URL")
	}
	configBody, err := os.ReadFile("config.json")
	if err != nil {
		logrus.Fatal(err)
	}
	var config ScoringConfig
	if err := json.Unmarshal(configBody, &config); err != nil {
		logrus.Fatal(err)
	}
	app := newApplication(token, publicURL, secret, chatID, config)
	frontendDir := os.Getenv("FRONTEND_DIR")
	if frontendDir == "" {
		frontendDir = "../Frontend/dist"
	}
	if _, err := os.Stat(frontendDir + "/index.html"); err != nil {
		logrus.Fatal(err)
	}
	address := os.Getenv("HTTP_ADDR")
	if address == "" {
		address = "127.0.0.1:9501"
	}
	server := &http.Server{Addr: address, Handler: app.routes(frontendDir)}
	logrus.WithFields(logrus.Fields{"address": address, "chat_id": chatID}).Info("verification service listening")
	logrus.Fatal(server.ListenAndServe())
}
