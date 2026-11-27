package main

import (
	"regexp"
	"strings"
)

type ScoringConfig struct {
	RejectScore int `json:"reject_score"`
	BIOKeywords []struct {
		Text  string `json:"text"`
		Score int    `json:"score"`
	} `json:"bio_keywords"`
}

type RiskScore struct {
	Score      int      `json:"score"`
	Reasons    []string `json:"reasons"`
	HasAvatar  *bool    `json:"has_avatar"`
	Suggestion string   `json:"suggestion"`
}

var englishName = regexp.MustCompile(`^[A-Za-z]+([ '-][A-Za-z]+)*$`)
var suspiciousUsername = regexp.MustCompile(`[A-Za-z0-9]{8,}`)

func scoreApplicant(request *ChatJoinRequest, hasAvatar *bool, config ScoringConfig) RiskScore {
	result := RiskScore{Reasons: []string{}, HasAvatar: hasAvatar, Suggestion: "⌛️等待验证"}
	if englishName.MatchString(request.From.FirstName) && englishName.MatchString(request.From.LastName) &&
		(request.Bio == nil || strings.TrimSpace(*request.Bio) == "") && suspiciousUsername.MatchString(request.From.Username) {
		result.Score += 30
		result.Reasons = append(result.Reasons, "英文 First Name 和 Last Name、无 BIO、Username 包含至少 8 位连续字母或数字 +30")
		if request.From.IsPremium {
			result.Score += 10
			result.Reasons = append(result.Reasons, "命中账号组合且为会员 +10")
		}
	}
	if hasAvatar != nil && !*hasAvatar {
		result.Score += 5
		result.Reasons = append(result.Reasons, "无头像 +5")
	}
	if request.Bio != nil {
		bio := strings.ToLower(*request.Bio)
		keywordScore := 0
		keywordText := ""
		for _, keyword := range config.BIOKeywords {
			if strings.Contains(bio, strings.ToLower(keyword.Text)) && keyword.Score > keywordScore {
				keywordScore = keyword.Score
				keywordText = keyword.Text
			}
		}
		if keywordScore > 0 {
			result.Score += keywordScore
			result.Reasons = append(result.Reasons, "BIO 关键词："+keywordText)
		}
	}
	if result.Score > 100 {
		result.Score = 100
	}
	if result.Score >= config.RejectScore {
		result.Suggestion = "🦵踢出"
	}
	return result
}
