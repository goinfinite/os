package apiController

import (
	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/useCase"
	"github.com/goinfinite/os/src/domain/valueObject"
	accountInfra "github.com/goinfinite/os/src/infra/account"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	sharedHelper "github.com/goinfinite/os/src/presentation/shared/helper"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
	tkInfraActivityRecord "github.com/goinfinite/tk/src/infra/activityRecord"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type SetupController struct {
	persistentDbSvc *internalDbInfra.PersistentDatabaseService
	trailDbSvc      *tkInfraDb.TrailDatabaseService
	inputReader     tkPresentation.ApiRequestInputReader
}

func NewSetupController(
	persistentDbSvc *internalDbInfra.PersistentDatabaseService,
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) *SetupController {
	return &SetupController{
		persistentDbSvc: persistentDbSvc,
		trailDbSvc:      trailDbSvc,
		inputReader:     tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *SetupController) Setup(echoContext echo.Context) error {
	requestBody, err := controller.inputReader.Reader(echoContext)
	if err != nil {
		return err
	}

	accountQueryRepo := accountInfra.NewAccountQueryRepo(controller.persistentDbSvc)
	accountCmdRepo := accountInfra.NewAccountCmdRepo(controller.persistentDbSvc)
	activityRecordCmdRepo := tkInfraActivityRecord.NewActivityRecordCmdRepo(
		controller.trailDbSvc,
	)

	username, err := valueObject.NewUsername(requestBody["username"])
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	password, err := tkValueObject.NewPassword(requestBody["password"])
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	isSuperAdmin := false

	operatorIpAddress := sharedHelper.LocalOperatorIpAddress
	if requestBody["operatorIpAddress"] != nil {
		operatorIpAddress, err = tkValueObject.NewIpAddress(
			requestBody["operatorIpAddress"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
	}

	createDto := dto.NewCreateAccount(
		username, password, isSuperAdmin, sharedHelper.LocalOperatorAccountId,
		operatorIpAddress,
	)

	err = useCase.CreateFirstAccount(
		accountQueryRepo, accountCmdRepo, activityRecordCmdRepo, createDto,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusInfraError, err.Error(),
			),
		)
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext,
		sharedHelper.NewLiaisonResponseNoMessage(
			tkPresentation.LiaisonResponseStatusCreated, "FirstAccountCreated",
		),
	)
}
