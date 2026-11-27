package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type TelegramMessage struct {
	ChatID      int64                 `json:"chat_id"`
	MessageID   int64                 `json:"message_id,omitempty"`
	Text        string                `json:"text"`
	ParseMode   string                `json:"parse_mode"`
	ReplyMarkup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

type TelegramError struct {
	Code        int
	Description string
}

func (err *TelegramError) Error() string {
	return fmt.Sprintf("Telegram error %d: %s", err.Code, err.Description)
}

func sendOrEditMessage(ctx context.Context, client *http.Client, endpoint string, message TelegramMessage) (int64, error) {
	message.ParseMode = "HTML"
	var result struct {
		MessageID int64 `json:"message_id"`
	}
	err := telegramRequest(ctx, client, endpoint, message, &result, 4)
	return result.MessageID, err
}

func telegramRequest(ctx context.Context, client *http.Client, endpoint string, payload any, result any, attempts int) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var lastErr error
	for attempt := 0; attempt < attempts; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return err
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := client.Do(request)
		if err != nil {
			lastErr = err.(*url.Error).Err
			continue
		}
		var envelope struct {
			OK          bool            `json:"ok"`
			Result      json.RawMessage `json:"result"`
			ErrorCode   int             `json:"error_code"`
			Description string          `json:"description"`
		}
		err = json.NewDecoder(response.Body).Decode(&envelope)
		response.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if response.StatusCode != http.StatusOK || !envelope.OK {
			lastErr = &TelegramError{Code: envelope.ErrorCode, Description: envelope.Description}
			continue
		}
		if result != nil {
			return json.Unmarshal(envelope.Result, result)
		}
		return nil
	}
	return lastErr
}
