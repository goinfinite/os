package api

import (
	"time"

	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	apiMiddleware "github.com/goinfinite/os/src/presentation/api/middleware"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func ApiInit(
	echoInstance *echo.Echo,
	apiBasePath string,
	persistentDbSvc *internalDbInfra.PersistentDatabaseService,
	transientDbSvc *tkInfraDb.TransientDatabaseService,
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) {
	baseRoute := echoInstance.Group(apiBasePath)

	echoInstance.Pre(apiMiddleware.AddTrailingSlash(apiBasePath))

	requestTimeout := 180 * time.Second
	echoInstance.Use(middleware.ContextTimeout(requestTimeout))

	echoInstance.Use(apiMiddleware.SetDefaultHeaders(apiBasePath))
	echoInstance.Use(apiMiddleware.ReadOnlyMode(apiBasePath))
	echoInstance.Use(apiMiddleware.SetDatabaseServices(
		persistentDbSvc, transientDbSvc, trailDbSvc,
	))
	echoInstance.Use(apiMiddleware.Authentication(apiBasePath, persistentDbSvc))

	router := NewRouter(baseRoute, transientDbSvc, persistentDbSvc, trailDbSvc)
	router.RegisterRoutes()
}
