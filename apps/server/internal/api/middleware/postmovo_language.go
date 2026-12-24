package middleware

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/openpost/backend/internal/wording"
)

const languageKey contextKey = "reader_language"

// ReaderLanguageMiddleware notes the language a request asks for (PostMovo).
func ReaderLanguageMiddleware(ctx huma.Context, next func(huma.Context)) {
	next(huma.WithValue(ctx, languageKey, wording.Requested(ctx.Header("Cookie"), ctx.Header("Accept-Language"))))
}

// ReaderLanguage is the language the request asks for, empty when it names none.
func ReaderLanguage(ctx context.Context) string {
	language, _ := ctx.Value(languageKey).(string)
	return language
}
