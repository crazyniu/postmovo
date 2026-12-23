//go:build !dev

package main

import (
	"embed"
	"io/fs"

	"github.com/labstack/echo/v4"
)

//go:embed all:public
var embeddedWeb embed.FS

func listenAddress(port string) string { return ":" + port }

func RegisterSpaRoutes(e *echo.Echo, publicURL string, managedEdition bool) {
	webFS, err := fs.Sub(embeddedWeb, "public")
	if err != nil {
		panic(err)
	}
	registerSpaRoutesFromFS(e, webFS, publicURL, managedEdition)
}
