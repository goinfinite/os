package apiController

import (
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	"github.com/goinfinite/os/src/presentation/liaison"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type VirtualHostController struct {
	virtualHostLiaison *liaison.VirtualHostLiaison
	inputReader        tkPresentation.ApiRequestInputReader
}

func NewVirtualHostController(
	persistentDbSvc *internalDbInfra.PersistentDatabaseService,
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) *VirtualHostController {
	return &VirtualHostController{
		virtualHostLiaison: liaison.NewVirtualHostLiaison(persistentDbSvc, trailDbSvc),
		inputReader:        tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *VirtualHostController) Read(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.Read(requestData),
	)
}

func (controller *VirtualHostController) Create(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.Create(requestData),
	)
}

func (controller *VirtualHostController) Update(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.Update(requestData),
	)
}

func (controller *VirtualHostController) Delete(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.Delete(requestData),
	)
}

func (controller *VirtualHostController) ReadWithMappings(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.ReadWithMappings(requestData),
	)
}

func (controller *VirtualHostController) CreateMapping(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.CreateMapping(requestData),
	)
}

func (controller *VirtualHostController) UpdateMapping(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.UpdateMapping(requestData),
	)
}

func (controller *VirtualHostController) DeleteMapping(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.DeleteMapping(requestData),
	)
}

func (controller *VirtualHostController) ReadMappingSecurityRules(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.ReadMappingSecurityRules(
			requestData,
		),
	)
}

func (controller *VirtualHostController) CreateMappingSecurityRule(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if requestData["allowedIps"] != nil {
		requestData["allowedIps"] = tkPresentation.StringSliceValueObjectParser(
			requestData["allowedIps"], tkValueObject.NewCidrBlock,
		)
	}

	if requestData["blockedIps"] != nil {
		requestData["blockedIps"] = tkPresentation.StringSliceValueObjectParser(
			requestData["blockedIps"], tkValueObject.NewCidrBlock,
		)
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.CreateMappingSecurityRule(requestData),
	)
}

func (controller *VirtualHostController) UpdateMappingSecurityRule(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if requestData["allowedIps"] != nil {
		requestData["allowedIps"] = tkPresentation.StringSliceValueObjectParser(
			requestData["allowedIps"], tkValueObject.NewCidrBlock,
		)
	}

	if requestData["blockedIps"] != nil {
		requestData["blockedIps"] = tkPresentation.StringSliceValueObjectParser(
			requestData["blockedIps"], tkValueObject.NewCidrBlock,
		)
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.UpdateMappingSecurityRule(requestData),
	)
}

func (controller *VirtualHostController) DeleteMappingSecurityRule(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.virtualHostLiaison.DeleteMappingSecurityRule(requestData),
	)
}
