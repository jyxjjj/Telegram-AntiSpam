package main

import (
	"html"
	"strconv"
	"strings"
)

const joinRequestIntroduction = `👋 这条消息来自你的入群申请。

你正在申请加入群 {{groupname}}({{grouplink}})。

`

const verificationRequirements = `本群开启了入群验证，你必须通过以下所有验证手段：
- <a href="https://developers.cloudflare.com/turnstile/">Cloudflare Turnstile</a>
- <a href="https://core.telegram.org/bots/features#web-login">Telegram OAuth</a>
- <a href="https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps">GitHub OAuth</a>
- <a href="https://en.wikipedia.org/wiki/Proof_of_work">Proof of Work 工作量证明</a>
- <a href="https://developer.mozilla.org/en-US/docs/Glossary/Fingerprinting">浏览器真实性验证</a>
才能加入本群。

`

const consentMessage = joinRequestIntroduction + verificationRequirements + `您需要先阅读我们的<a href="{{policiesurl}}">隐私政策</a>，并点击下方按钮表示同意。
同意后，请点击出现的新按钮打开浏览器，开始验证流程。`

const verificationMessage = joinRequestIntroduction + verificationRequirements + `您已同意我们的<a href="{{policiesurl}}">隐私政策</a>。
请点击下方按钮打开浏览器，开始验证流程。`

const rejectedMessage = joinRequestIntroduction + `对不起，在您尝试验证期间，已有管理员选择拒绝您的入群申请。
我们目前不支持申诉，请直接尝试重新验证。`

const bannedMessage = joinRequestIntroduction + `对不起，在您尝试验证期间，已有管理员选择拒绝您的入群申请并将您封禁。
我们目前不支持申诉，您当前无法加入本群。`

const ruleRejectedMessage = joinRequestIntroduction + `对不起，我们的自动验证规则不允许您加入本群，请尝试修改您的所有资料后重试。
我们目前不支持申诉。`

const groupReviewMessage = `用户 {{userlink}} 尝试加入本群。
用户信息综合得分：{{score}}
AI建议操作：{{aisuggestion}}`

const groupRuleRejectedMessage = `用户 {{userlink}} 尝试加入本群。
用户信息综合得分：{{score}}
触发安全检测规则，已自动拒绝。`

const groupAdminRejectedMessage = `{{applicantlink}} 的入群验证已被管理员 {{userlink}} 拒绝。`

const groupAdminBannedMessage = `{{applicantlink}} 的入群验证已被管理员 {{userlink}} 拒绝，并封禁。`

const completedMessage = joinRequestIntroduction + `验证完成，您的入群申请已通过。`

const groupCompletedMessage = `用户 {{applicantlink}} 已通过入群验证。
用户信息综合得分：{{score}}`

const requestUnavailableMessage = joinRequestIntroduction + `您的入群申请已失效，请重新提交入群申请后验证。`

const groupUnavailableMessage = `用户 {{applicantlink}} 的入群申请已失效。`

const externallyApprovedMessage = joinRequestIntroduction + `您的入群申请已通过。`

const groupExternallyApprovedMessage = `用户 {{applicantlink}} 的入群申请已通过。`

type MessageValues struct {
	UserID       int64
	ApplicantID  int64
	GroupName    string
	GroupLink    string
	PoliciesURL  string
	Score        int
	AISuggestion string
}

func renderMessage(template string, values MessageValues) string {
	userID := strconv.FormatInt(values.UserID, 10)
	applicantID := strconv.FormatInt(values.ApplicantID, 10)
	return strings.NewReplacer(
		"{{userlink}}", `<a href="tg://user?id=`+userID+`">`+userID+`</a>`,
		"{{userid}}", userID,
		"{{applicantlink}}", `<a href="tg://user?id=`+applicantID+`">`+applicantID+`</a>`,
		"{{groupname}}", html.EscapeString(values.GroupName),
		"{{grouplink}}", html.EscapeString(values.GroupLink),
		"{{policiesurl}}", html.EscapeString(values.PoliciesURL),
		"{{score}}", strconv.Itoa(values.Score),
		"{{aisuggestion}}", html.EscapeString(values.AISuggestion),
	).Replace(template)
}

type InlineKeyboardButton struct {
	Text         string `json:"text"`
	CallbackData string `json:"callback_data,omitempty"`
	URL          string `json:"url,omitempty"`
}

type InlineKeyboardMarkup struct {
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

func consentKeyboard(callbackData string) *InlineKeyboardMarkup {
	return &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{
		{Text: "✅我同意隐私政策", CallbackData: callbackData},
	}}}
}

func verificationKeyboard(verificationURL string) *InlineKeyboardMarkup {
	return &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{
		{Text: "🔐点击开始认证", URL: verificationURL},
	}}}
}

func moderationKeyboard(banCallbackData string, rejectCallbackData string) *InlineKeyboardMarkup {
	return &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{
		{Text: "❌封禁", CallbackData: banCallbackData},
		{Text: "🦵踢出", CallbackData: rejectCallbackData},
	}}}
}
