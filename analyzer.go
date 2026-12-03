package main

import (
	"math"
	"strings"
	"unicode"
)

// Самые частые пароли. Если пароль в этом списке, он слабый независимо от длины.
var commonPasswords = map[string]bool{
	"password": true, "password1": true, "passw0rd": true, "123456": true,
	"12345678": true, "123456789": true, "1234567890": true, "111111": true,
	"123123": true, "qwerty": true, "qwerty123": true, "qazwsx": true,
	"abc123": true, "iloveyou": true, "admin": true, "letmein": true,
	"monkey": true, "dragon": true, "пароль": true, "йцукен": true,
}

// Result описывает оценку пароля. Сам пароль в результат не попадает.
type Result struct {
	Score    int      // 0..100
	Label    string   // слабый, средний, хороший, сильный
	Entropy  float64  // примерное число бит энтропии
	Length   int      // длина в символах
	Problems []string // что сделано плохо
	Tips     []string // что улучшить
}

// Analyze оценивает пароль. Ничего никуда не отправляет.
func Analyze(pw string) Result {
	runes := []rune(pw)
	n := len(runes)

	var lower, upper, digit, other, cyrillic bool
	for _, r := range runes {
		switch {
		case unicode.IsLower(r):
			lower = true
		case unicode.IsUpper(r):
			upper = true
		case unicode.IsDigit(r):
			digit = true
		default:
			other = true
		}
		if unicode.Is(unicode.Cyrillic, r) {
			cyrillic = true
		}
	}

	pool := 0
	if lower || upper {
		pool += 26
		if cyrillic {
			pool += 33 // в русском алфавите 33 буквы, учитываем это приблизительно
		}
	}
	if digit {
		pool += 10
	}
	if other {
		pool += 33
	}

	entropy := 0.0
	if pool > 0 && n > 0 {
		entropy = float64(n) * math.Log2(float64(pool))
	}

	// 80 бит считаем очень надёжным паролем
	score := int(math.Min(100, entropy/80*100))

	res := Result{Entropy: entropy, Length: n}

	if commonPasswords[strings.ToLower(pw)] {
		res.Problems = append(res.Problems, "Этот пароль есть в списках самых частых, его подбирают первым")
		score = clamp(score, 0, 5)
	}
	if n < 8 {
		res.Problems = append(res.Problems, "Короче 8 символов")
		score = clamp(score, 0, 20)
	}
	if hasRepeat(runes) {
		res.Problems = append(res.Problems, "Один и тот же символ повторяется подряд три раза и больше")
		score -= 15
	}
	if hasSequence(runes) {
		res.Problems = append(res.Problems, "Есть простые последовательности вроде abc или 123")
		score -= 10
	}
	res.Score = clamp(score, 0, 100)

	if n < 12 {
		res.Tips = append(res.Tips, "Сделай длиннее, лучше 12 символов и больше: длина важнее всего")
	}
	if !upper && !cyrillic {
		res.Tips = append(res.Tips, "Добавь заглавные буквы")
	}
	if !digit {
		res.Tips = append(res.Tips, "Добавь цифры")
	}
	if !other {
		res.Tips = append(res.Tips, "Добавь знаки: ! ? # $ % & и так далее")
	}
	if res.Score < 80 {
		res.Tips = append(res.Tips, "Не используй один пароль на разных сайтах, для этого подойдёт менеджер паролей")
	}
	if len(res.Problems) == 0 && len(res.Tips) == 0 {
		res.Tips = append(res.Tips, "Хороший пароль, так держать")
	}

	res.Label = label(res.Score)
	return res
}

func label(score int) string {
	switch {
	case score < 30:
		return "слабый"
	case score < 60:
		return "средний"
	case score < 80:
		return "хороший"
	default:
		return "сильный"
	}
}

// hasRepeat ищет три одинаковых символа подряд.
func hasRepeat(r []rune) bool {
	for i := 0; i+2 < len(r); i++ {
		if r[i] == r[i+1] && r[i] == r[i+2] {
			return true
		}
	}
	return false
}

// hasSequence ищет три подряд идущих символа по возрастанию или убыванию (abc, 321).
func hasSequence(r []rune) bool {
	for i := 0; i+2 < len(r); i++ {
		a, b, c := r[i], r[i+1], r[i+2]
		if !isSeqChar(a) || !isSeqChar(b) || !isSeqChar(c) {
			continue
		}
		if b == a+1 && c == b+1 {
			return true
		}
		if b == a-1 && c == b-1 {
			return true
		}
	}
	return false
}

func isSeqChar(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
