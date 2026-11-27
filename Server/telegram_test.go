package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestSendOrEditMessageRetries(t *testing.T) {
	for _, method := range []string{"sendMessage", "editMessageText"} {
		for _, succeed := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/succeed=%t", method, succeed), func(t *testing.T) {
				t.Parallel()
				var mu sync.Mutex
				var attempts []time.Time
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					mu.Lock()
					defer mu.Unlock()
					attempts = append(attempts, time.Now())
					if r.Method != http.MethodPost || r.URL.Path != "/"+method {
						t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
					}
					var message TelegramMessage
					if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
						t.Errorf("decode message: %v", err)
					}
					if message.ChatID != 123 || message.Text != "test" || message.ParseMode != "HTML" {
						t.Errorf("unexpected message: %+v", message)
					}
					if method == "editMessageText" && message.MessageID != 7 {
						t.Errorf("edit message ID = %d, want 7", message.MessageID)
					}
					w.Header().Set("Content-Type", "application/json")
					if succeed && len(attempts) == 4 {
						fmt.Fprint(w, `{"ok":true,"result":{"message_id":7}}`)
						return
					}
					fmt.Fprint(w, `{"ok":false,"error_code":500,"description":"test failure"}`)
				}))
				defer server.Close()
				message := TelegramMessage{ChatID: 123, Text: "test"}
				if method == "editMessageText" {
					message.MessageID = 7
				}
				id, err := sendOrEditMessage(context.Background(), server.Client(), server.URL+"/"+method, message)
				if succeed && (err != nil || id != 7) {
					t.Fatalf("message ID = %d, error = %v", id, err)
				}
				if !succeed && err == nil {
					t.Fatal("expected error after retry exhaustion")
				}
				mu.Lock()
				defer mu.Unlock()
				if len(attempts) != 4 {
					t.Fatalf("attempts = %d, want 4", len(attempts))
				}
				for i := 1; i < len(attempts); i++ {
					if interval := attempts[i].Sub(attempts[i-1]); interval < time.Second {
						t.Errorf("retry interval = %s, want at least 1s", interval)
					}
				}
			})
		}
	}
}

func TestSendOrEditMessageSucceedsWithoutRetry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		fmt.Fprint(w, `{"ok":true,"result":{"message_id":9}}`)
	}))
	defer server.Close()
	id, err := sendOrEditMessage(context.Background(), server.Client(), server.URL, TelegramMessage{ChatID: 123, Text: "test"})
	if err != nil || id != 9 || attempts != 1 {
		t.Fatalf("message ID = %d, error = %v, attempts = %d", id, err, attempts)
	}
}
