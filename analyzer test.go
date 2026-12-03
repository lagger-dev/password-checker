package main

import "testing"

func TestCommonPasswordIsWeak(t *testing.T) {
	r := Analyze("password")
	if r.Score > 5 {
		t.Fatalf("password score = %d, want <= 5", r.Score)
	}
	if len(r.Problems) == 0 {
		t.Fatal("expected a problem for a common password")
	}
}

func TestShortPasswordIsCapped(t *testing.T) {
	r := Analyze("Xk9#")
	if r.Score > 20 {
		t.Fatalf("short password score = %d, want <= 20", r.Score)
	}
}

func TestRepeatsAndSequencesArePenalized(t *testing.T) {
	if !hasRepeat([]rune("aaab")) {
		t.Error("aaa should count as repeat")
	}
	if hasRepeat([]rune("aabb")) {
		t.Error("aabb should not count as repeat")
	}
	if !hasSequence([]rune("xabc9")) {
		t.Error("abc should count as sequence")
	}
	if !hasSequence([]rune("x321")) {
		t.Error("321 should count as sequence")
	}
	if hasSequence([]rune("a1b2")) {
		t.Error("a1b2 should not count as sequence")
	}
}

func TestStrongPasswordIsHigh(t *testing.T) {
	r := Analyze("Xk9#mP2$vL7!qR4@wZ8&")
	if r.Score < 80 {
		t.Fatalf("strong password score = %d, want >= 80", r.Score)
	}
	if r.Label != "сильный" {
		t.Fatalf("label = %q, want сильный", r.Label)
	}
}

func TestEmptyIsZero(t *testing.T) {
	r := Analyze("")
	if r.Score != 0 || r.Entropy != 0 {
		t.Fatalf("empty: score=%d entropy=%f", r.Score, r.Entropy)
	}
}

func TestResultDoesNotContainPassword(t *testing.T) {
	const secret = "MySecretPass123!"
	r := Analyze(secret)
	for _, s := range append(append([]string{}, r.Problems...), r.Tips...) {
		if containsFold(s, secret) {
			t.Fatalf("advice contains the password: %q", s)
		}
	}
}

func containsFold(s, sub string) bool {
	return len(sub) > 0 && indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
