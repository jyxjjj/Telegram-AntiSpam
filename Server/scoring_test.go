package main

import (
	"encoding/json"
	"testing"
)

func TestApplicantCombinationScore(t *testing.T) {
	present, absent := true, false
	bio := "test"
	for _, test := range []struct {
		name   string
		user   User
		bio    *string
		avatar *bool
		score  int
	}{
		{"combination", User{FirstName: "John", LastName: "Doe", Username: "abcdefgh"}, nil, &present, 30},
		{"premium combination", User{FirstName: "John", LastName: "Doe", Username: "abcdefgh", IsPremium: true}, nil, &present, 40},
		{"premium alone", User{FirstName: "RW", Username: "abcdefgh", IsPremium: true}, nil, &present, 0},
		{"BIO present", User{FirstName: "John", LastName: "Doe", Username: "abcdefgh", IsPremium: true}, &bio, &present, 0},
		{"short username", User{FirstName: "John", LastName: "Doe", Username: "abcdefg"}, nil, &present, 0},
		{"non-English name", User{FirstName: "神林", LastName: "Shen", Username: "abcdefgh"}, nil, &present, 0},
		{"no avatar", User{FirstName: "RW"}, nil, &absent, 5},
		{"unknown avatar", User{FirstName: "RW"}, nil, nil, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := scoreApplicant(&ChatJoinRequest{From: test.user, Bio: test.bio}, test.avatar, ScoringConfig{RejectScore: 50})
			if result.Score != test.score {
				t.Fatalf("score %d, want %d", result.Score, test.score)
			}
		})
	}
}

func TestKeywordsOnlyMatchBIO(t *testing.T) {
	var config ScoringConfig
	json.Unmarshal([]byte(`{"reject_score":50,"bio_keywords":[{"text":"spam","score":30},{"text":"test spam","score":60}]}`), &config)
	request := &ChatJoinRequest{From: User{FirstName: "test spam", Username: "testspam"}}
	if result := scoreApplicant(request, nil, config); result.Score != 0 {
		t.Fatal("keyword matched outside BIO")
	}
	bio := "TEST SPAM"
	request.Bio = &bio
	result := scoreApplicant(request, nil, config)
	if result.Score != 60 || result.Suggestion != "🦵踢出" {
		t.Fatalf("keyword result %+v", result)
	}
}
