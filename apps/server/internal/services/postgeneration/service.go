package postgeneration

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/openpost/backend/internal/ai"
	"github.com/openpost/backend/internal/providerlimits"
	"github.com/rivo/uniseg"
)

const (
	maxGeneratedLength = 12000
	maxOutputTokens    = 6000
	generationTimeout  = 30 * time.Second
)

var (
	ErrInvalidInput    = errors.New("invalid post generation input")
	ErrInvalidResponse = errors.New("invalid post generation response")
)

type Builder interface {
	Shorten(context.Context, ShortenInput) (ShortenResult, error)
	Write(context.Context, WritingInput, GenerateFunc) ([]WritingSuggestion, error)
}

type Service struct {
	generator ai.Generator
	model     string
}

func New(generator ai.Generator, model string) (*Service, error) {
	if generator == nil || strings.TrimSpace(model) == "" {
		return nil, ErrInvalidInput
	}
	return &Service{generator: generator, model: strings.TrimSpace(model)}, nil
}

// Match links as a whole so punctuation cleanup cannot rewrite a path or query.
var writingPunctuation = regexp.MustCompile(`(?i)https?://[^[:space:]]+| ?[—–] ?`)

func normalizeWritingPunctuation(text string) string {
	return strings.TrimSpace(writingPunctuation.ReplaceAllStringFunc(text, func(part string) string {
		if strings.TrimSpace(part) == "—" || strings.TrimSpace(part) == "–" {
			return ", "
		}
		return part
	}))
}

func fitTextToLimit(platform, text string, limit int) string {
	text = strings.TrimSpace(text)
	if limit <= 0 || providerlimits.TextLength(platform, text) <= limit {
		return text
	}

	boundaries := []int{0}
	graphemes := uniseg.NewGraphemes(text)
	for graphemes.Next() {
		_, end := graphemes.Positions()
		boundaries = append(boundaries, end)
	}

	left, right, best := 1, len(boundaries)-1, 0
	for left <= right {
		middle := left + (right-left)/2
		candidate := strings.TrimSpace(text[:boundaries[middle]])
		if providerlimits.TextLength(platform, candidate) <= limit {
			best = middle
			left = middle + 1
			continue
		}
		right = middle - 1
	}
	if best == 0 {
		return ""
	}

	candidate := strings.TrimSpace(text[:boundaries[best]])
	if best < len(boundaries)-1 && !endsAtWordBoundary(candidate, text[boundaries[best]:]) {
		if boundary := strings.LastIndexFunc(candidate, unicode.IsSpace); boundary > 0 {
			candidate = strings.TrimSpace(candidate[:boundary])
		}
	}
	return candidate
}

func endsAtWordBoundary(candidate, remainder string) bool {
	if candidate == "" || remainder == "" {
		return true
	}
	last, _ := utf8.DecodeLastRuneInString(candidate)
	first, _ := utf8.DecodeRuneInString(remainder)
	return unicode.IsSpace(last) || unicode.IsSpace(first)
}
