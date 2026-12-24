package apiController

import (
	"github.com/goinfinite/os/src/presentation/liaison"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type CronController struct {
	cronLiaison *liaison.CronLiaison
	inputReader tkPresentation.ApiRequestInputReader
}

func NewCronController(
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) *CronController {
	return &CronController{
		cronLiaison: liaison.NewCronLiaison(trailDbSvc),
		inputReader: tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *CronController) Read(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.cronLiaison.Read(requestData),
	)
}

func (controller *CronController) Create(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.cronLiaison.Create(requestData),
	)
}

func (controller *CronController) Update(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.cronLiaison.Update(requestData),
	)
}

func (controller *CronController) Delete(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.cronLiaison.Delete(requestData),
	)
}
