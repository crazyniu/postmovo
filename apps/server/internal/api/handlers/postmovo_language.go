package handlers

import (
	"context"
	"log"

	"github.com/uptrace/bun"

	"github.com/openpost/backend/internal/api/middleware"
	"github.com/openpost/backend/internal/models"
)

// PostMovo: the server writes to people in the language they read the app in.
// The request that opens a visit keeps it: /app/bootstrap in the web app,
// /auth/me in the phone app.

// rememberLanguage stores the language of a signed-in visit. When that fails,
// the next visit tells it again.
func rememberLanguage(ctx context.Context, db bun.IDB, user *models.User) {
	language := middleware.ReaderLanguage(ctx)
	if language == "" || language == user.Language || middleware.GetSessionID(ctx) == "" {
		return
	}
	if _, err := db.NewUpdate().Model((*models.User)(nil)).Set("language = ?", language).
		Where("id = ?", user.ID).Exec(ctx); err != nil {
		log.Printf("[Language] Could not store the language of user %s: %v", user.ID, err)
	}
}

// writeTo is the language for a mail about this request: the one it asks for,
// else the one the person used last.
func writeTo(ctx context.Context, user *models.User) string {
	if language := middleware.ReaderLanguage(ctx); language != "" || user == nil {
		return language
	}
	return user.Language
}
