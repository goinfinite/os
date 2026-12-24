package apiController

import (
	"github.com/goinfinite/os/src/domain/valueObject"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	"github.com/goinfinite/os/src/presentation/liaison"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type DatabaseController struct {
	persistentDbService *internalDbInfra.PersistentDatabaseService
	databaseLiaison     *liaison.DatabaseLiaison
	inputReader         tkPresentation.ApiRequestInputReader
}

func NewDatabaseController(
	persistentDbService *internalDbInfra.PersistentDatabaseService,
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) *DatabaseController {
	return &DatabaseController{
		persistentDbService: persistentDbService,
		databaseLiaison: liaison.NewDatabaseLiaison(
			persistentDbService, trailDbSvc,
		),
		inputReader: tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *DatabaseController) Read(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.databaseLiaison.Read(requestData),
	)
}

func (controller *DatabaseController) Create(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.databaseLiaison.Create(requestData),
	)
}

func (controller *DatabaseController) Delete(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.databaseLiaison.Delete(requestData),
	)
}

func (controller *DatabaseController) CreateUser(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if requestData["privileges"] != nil {
		if requestData["privileges"] == "" {
			delete(requestData, "privileges")
		}

		requestData["privileges"] = tkPresentation.StringSliceValueObjectParser(
			requestData["privileges"], valueObject.NewDatabasePrivilege,
		)
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.databaseLiaison.CreateUser(requestData),
	)
}

func (controller *DatabaseController) DeleteUser(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.databaseLiaison.DeleteUser(requestData),
	)
}
