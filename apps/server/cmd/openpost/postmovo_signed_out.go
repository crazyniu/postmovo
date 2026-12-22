package main

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// signedOutAtRoot reports a plain visit to the app's root without a session cookie. The web app
// sends such a visitor to the sign-in page, but only after it has downloaded the whole start page.
func signedOutAtRoot(c echo.Context) bool {
	if c.Request().URL.RawQuery != "" {
		return false
	}
	cookie, err := c.Cookie("openpost_session")
	return err != nil || strings.TrimSpace(cookie.Value) == ""
}

func redirectToSignIn(c echo.Context) error {
	c.Response().Header().Set(echo.HeaderCacheControl, "no-store")
	c.Response().Header().Add(echo.HeaderVary, echo.HeaderCookie)
	return c.Redirect(http.StatusFound, "/login")
}
