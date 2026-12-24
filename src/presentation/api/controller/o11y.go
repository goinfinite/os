package apiController

import (
	"github.com/goinfinite/os/src/presentation/liaison"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type O11yController struct {
	o11yLiaison *liaison.O11yLiaison
}

func NewO11yController(
	transientDbService *tkInfraDb.TransientDatabaseService,
) *O11yController {
	return &O11yController{
		o11yLiaison: liaison.NewO11yLiaison(transientDbService),
	}
}

func (controller *O11yController) ReadOverview(c echo.Context) error {
	return tkPresentation.LiaisonApiResponseEmitter(
		c, controller.o11yLiaison.ReadOverview(),
	)
}
