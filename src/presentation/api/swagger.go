package api

import (
	_ "embed"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

//go:embed docs/swagger.json
var swaggerJson []byte

//go:embed docs/swagger.yaml
var swaggerYaml []byte

//go:embed docs/index.html
var swaggerIndexHtml []byte

func (router Router) swaggerRoute() {
	swaggerGroup := router.baseRoute.Group("/swagger")
	swaggerGroup.GET("/", func(echoContext echo.Context) error {
		baseHref, assertOk := echoContext.Get("baseHref").(string)
		if !assertOk {
			return echoContext.NoContent(http.StatusInternalServerError)
		}

		requestPath := echoContext.Request().URL.Path
		indexPath := baseHref + strings.TrimPrefix(requestPath, "/") + "index.html"

		return echoContext.Redirect(http.StatusMovedPermanently, indexPath)
	})
	swaggerGroup.GET("/index.html", func(echoContext echo.Context) error {
		contentType := "text/html; charset=utf-8"
		echoContext.Response().Header().Set("Content-Type", contentType)
		return echoContext.Blob(http.StatusOK, contentType, swaggerIndexHtml)
	})
	swaggerGroup.GET("/doc.json", func(echoContext echo.Context) error {
		contentType := "application/json; charset=utf-8"
		echoContext.Response().Header().Set("Content-Type", contentType)
		return echoContext.Blob(http.StatusOK, contentType, swaggerJson)
	})
	swaggerGroup.GET("/doc.yaml", func(echoContext echo.Context) error {
		contentType := "text/plain; charset=utf-8"
		echoContext.Response().Header().Set("Content-Type", contentType)
		return echoContext.Blob(http.StatusOK, contentType, swaggerYaml)
	})
}
