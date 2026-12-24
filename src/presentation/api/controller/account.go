package apiController

import (
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	"github.com/goinfinite/os/src/presentation/liaison"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type AccountController struct {
	accountLiaison *liaison.AccountLiaison
	inputReader    tkPresentation.ApiRequestInputReader
}

func NewAccountController(
	persistentDbSvc *internalDbInfra.PersistentDatabaseService,
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) *AccountController {
	return &AccountController{
		accountLiaison: liaison.NewAccountLiaison(persistentDbSvc, trailDbSvc),
		inputReader:    tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *AccountController) Read(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.accountLiaison.Read(requestData),
	)
}

func (controller *AccountController) Create(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.accountLiaison.Create(requestData),
	)
}

func (controller *AccountController) Update(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.accountLiaison.Update(requestData),
	)
}

func (controller *AccountController) Delete(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.accountLiaison.Delete(requestData),
	)
}

func (controller *AccountController) CreateSecureAccessPublicKey(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.accountLiaison.CreateSecureAccessPublicKey(requestData),
	)
}

func (controller *AccountController) DeleteSecureAccessPublicKey(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.accountLiaison.DeleteSecureAccessPublicKey(requestData),
	)
}
