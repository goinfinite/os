package apiController

import (
	"errors"
	"log/slog"
	"time"

	"github.com/goinfinite/os/src/domain/useCase"
	"github.com/goinfinite/os/src/domain/valueObject"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	servicesInfra "github.com/goinfinite/os/src/infra/services"
	"github.com/goinfinite/os/src/presentation/liaison"
	sharedHelper "github.com/goinfinite/os/src/presentation/shared/helper"
	tkVoUtil "github.com/goinfinite/tk/src/domain/valueObject/util"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type ServicesController struct {
	servicesLiaison *liaison.ServicesLiaison
	persistentDbSvc *internalDbInfra.PersistentDatabaseService
	inputReader     tkPresentation.ApiRequestInputReader
}

func NewServicesController(
	persistentDbService *internalDbInfra.PersistentDatabaseService,
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) *ServicesController {
	return &ServicesController{
		servicesLiaison: liaison.NewServicesLiaison(persistentDbService, trailDbSvc),
		persistentDbSvc: persistentDbService,
		inputReader:     tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *ServicesController) ReadInstalledItems(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.servicesLiaison.ReadInstalledItems(requestData),
	)
}

func (controller *ServicesController) ReadInstallablesItems(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.servicesLiaison.ReadInstallableItems(requestData),
	)
}

func (controller *ServicesController) transformRawEnvsInterfaceSliceToMap(
	rawEnvsInterface []any,
) map[string]any {
	rawEnvsMap := map[string]any{}

	for rawEnvIndex, rawEnvInterface := range rawEnvsInterface {
		rawEnvMap, assertOk := rawEnvInterface.(map[string]any)
		if !assertOk {
			slog.Debug("InvalidEnvStructure", slog.Int("envIndex", rawEnvIndex))
			continue
		}

		envVarNameStr, err := tkVoUtil.InterfaceToString(rawEnvMap["name"])
		if err != nil {
			slog.Debug("EnvVarNameMustBeString", slog.Int("envIndex", rawEnvIndex))
			continue
		}
		rawEnvsMap[envVarNameStr] = rawEnvMap["value"]
	}

	return rawEnvsMap
}

func (controller *ServicesController) parseRawEnvs(
	rawEnvsUnknownType any,
) ([]valueObject.ServiceEnv, error) {
	serviceEnvs := []valueObject.ServiceEnv{}

	var rawEnvsMap map[string]any
	switch rawEnvsValues := rawEnvsUnknownType.(type) {
	case string, []string:
		return tkPresentation.StringSliceValueObjectParser(
			rawEnvsValues, valueObject.NewServiceEnv,
		), nil
	case []any:
		rawEnvsMap = controller.transformRawEnvsInterfaceSliceToMap(rawEnvsValues)
	case map[string]any:
		rawEnvsMap = rawEnvsValues
	default:
		return serviceEnvs, errors.New("EnvsMustBeStringOrStringSliceOrMapOrMapSlice")
	}

	for envVarName, envVarValue := range rawEnvsMap {
		envValueStr, err := tkVoUtil.InterfaceToString(envVarValue)
		if err != nil {
			slog.Debug("InvalidServiceEnvValue", slog.Any("envVarName", envVarName))
			continue
		}

		serviceEnvStr := envVarName + "=" + envValueStr
		serviceEnv, err := valueObject.NewServiceEnv(serviceEnvStr)
		if err != nil {
			slog.Debug(err.Error(), slog.Any("envVarName", envVarName))
			continue
		}

		serviceEnvs = append(serviceEnvs, serviceEnv)
	}

	return serviceEnvs, nil
}

func (controller *ServicesController) transformRawPortBindingsInterfaceSliceToMap(
	rawPortBindingsInterface []any,
) map[string]any {
	rawPortBindingsMap := map[string]any{}

	for rawPortBindingIndex, rawPortBindingInterface := range rawPortBindingsInterface {
		rawPortBindingMap, assertOk := rawPortBindingInterface.(map[string]any)
		if !assertOk {
			slog.Debug(
				"InvalidPortBindingStructure",
				slog.Int("portBindingIndex", rawPortBindingIndex),
			)
			continue
		}

		portStr, err := tkVoUtil.InterfaceToString(rawPortBindingMap["port"])
		if err != nil {
			slog.Debug(
				"PortBindingPortBeString",
				slog.Int("portBindingIndex", rawPortBindingIndex),
			)
			continue
		}
		rawPortBindingsMap[portStr] = rawPortBindingMap["protocol"]
	}

	return rawPortBindingsMap
}

func (controller *ServicesController) parseRawPortBindings(
	rawPortBindingsUnknownType any,
) ([]valueObject.PortBinding, error) {
	portBindings := []valueObject.PortBinding{}

	var rawPortBindingsInterfaceSlice []any
	switch rawPortBindingsValues := rawPortBindingsUnknownType.(type) {
	case string, []string:
		return tkPresentation.StringSliceValueObjectParser(
			rawPortBindingsValues, valueObject.NewPortBinding,
		), nil
	case []any:
		rawPortBindingsInterfaceSlice = rawPortBindingsValues
	case map[string]any:
		rawPortBindingsInterfaceSlice = []any{rawPortBindingsValues}
	default:
		return portBindings, errors.New(
			"PortBindingsMustBeStringOrStringSliceOrMapOrMapSlice",
		)
	}

	rawPortBindingsMap := controller.transformRawPortBindingsInterfaceSliceToMap(
		rawPortBindingsInterfaceSlice,
	)

	rawPortBindingIndex := -1
	for port, protocol := range rawPortBindingsMap {
		rawPortBindingIndex++

		protocolStr, err := tkVoUtil.InterfaceToString(protocol)
		if err != nil {
			slog.Debug(
				"InvalidPortBindingProtocol",
				slog.Int("portBindingIndex", rawPortBindingIndex),
			)
			continue
		}

		portBindingStr := port + "/" + protocolStr
		portBinding, err := valueObject.NewPortBinding(portBindingStr)
		if err != nil {
			slog.Debug(err.Error(), slog.Any("port", port))
			continue
		}

		portBindings = append(portBindings, portBinding)
	}

	return portBindings, nil
}

func (controller *ServicesController) CreateInstallable(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	var err error

	envs := []valueObject.ServiceEnv{}
	if requestData["envs"] != nil {
		envs, err = controller.parseRawEnvs(requestData["envs"])
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
	}
	requestData["envs"] = envs

	portBindings := []valueObject.PortBinding{}
	if requestData["portBindings"] != nil {
		portBindings, err = controller.parseRawPortBindings(
			requestData["portBindings"],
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
	requestData["portBindings"] = portBindings

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.servicesLiaison.CreateInstallable(requestData, true),
	)
}

func (controller *ServicesController) CreateCustom(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	var err error

	envs := []valueObject.ServiceEnv{}
	if requestData["envs"] != nil {
		envs, err = controller.parseRawEnvs(requestData["envs"])
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
	}
	requestData["envs"] = envs

	portBindings := []valueObject.PortBinding{}
	if requestData["portBindings"] != nil {
		portBindings, err = controller.parseRawPortBindings(
			requestData["portBindings"],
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
	requestData["portBindings"] = portBindings

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.servicesLiaison.CreateCustom(requestData),
	)
}

func (controller *ServicesController) Update(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if requestData["envs"] != nil {
		rawEnvs, err := controller.parseRawEnvs(requestData["envs"])
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
		requestData["envs"] = rawEnvs
	}

	if requestData["portBindings"] != nil {
		rawPortBindings, err := controller.parseRawPortBindings(
			requestData["portBindings"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
		requestData["portBindings"] = rawPortBindings
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.servicesLiaison.Update(requestData),
	)
}

func (controller *ServicesController) Delete(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}
	requestData["name"] = requestData["svcName"]

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.servicesLiaison.Delete(requestData),
	)
}

func (controller *ServicesController) AutoRefreshServiceInstallableItems() {
	refreshIntervalHours := 24 / useCase.RefreshServiceInstallableItemsAmountPerDay

	taskInterval := time.Duration(refreshIntervalHours) * time.Hour
	timer := time.NewTicker(taskInterval)
	defer timer.Stop()

	servicesCmdRepo := servicesInfra.NewServicesCmdRepo(
		controller.persistentDbSvc,
	)
	for range timer.C {
		useCase.RefreshServiceInstallableItems(servicesCmdRepo)
	}
}
