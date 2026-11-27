package main

import (
	"strings"
	"testing"
)

func TestRenderMessageLinksAndEscaping(t *testing.T) {
	values := MessageValues{
		UserID:       123,
		ApplicantID:  456,
		GroupName:    `A & <B> {{userid}}`,
		GroupLink:    "https://t.me/test_group",
		PoliciesURL:  "https://example.com/policies",
		Score:        40,
		AISuggestion: "⌛️等待验证",
	}
	got := renderMessage(`{{userlink}} {{userid}} {{applicantlink}} {{groupname}}`, values)
	want := `<a href="tg://user?id=123">123</a> 123 <a href="tg://user?id=456">456</a> A &amp; &lt;B&gt; {{userid}}`
	if got != want {
		t.Fatalf("rendered message = %q, want %q", got, want)
	}

	values.GroupName = "Test Group"
	for _, template := range []string{
		consentMessage, verificationMessage, rejectedMessage, bannedMessage, ruleRejectedMessage,
		groupReviewMessage, groupRuleRejectedMessage, groupAdminRejectedMessage, groupAdminBannedMessage,
		completedMessage, groupCompletedMessage, requestUnavailableMessage, groupUnavailableMessage,
		externallyApprovedMessage, groupExternallyApprovedMessage,
	} {
		if result := renderMessage(template, values); strings.Contains(result, "{{") {
			t.Errorf("unresolved placeholder in %q", result)
		}
	}
}

func TestConsentAndVerificationKeyboards(t *testing.T) {
	consent := consentKeyboard("consent:456").InlineKeyboard
	if len(consent) != 1 || len(consent[0]) != 1 || consent[0][0].CallbackData != "consent:456" || consent[0][0].URL != "" {
		t.Fatalf("unexpected consent keyboard: %+v", consent)
	}
	verification := verificationKeyboard("https://example.com/verify").InlineKeyboard
	if len(verification) != 1 || len(verification[0]) != 1 || verification[0][0].URL != "https://example.com/verify" || verification[0][0].CallbackData != "" {
		t.Fatalf("unexpected verification keyboard: %+v", verification)
	}
}
