package apiController

import (
	"errors"
	"log/slog"

	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/entity"
	"github.com/goinfinite/os/src/domain/valueObject"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	"github.com/goinfinite/os/src/presentation/liaison"
	sharedHelper "github.com/goinfinite/os/src/presentation/shared/helper"
	tkVoUtil "github.com/goinfinite/tk/src/domain/valueObject/util"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type RuntimeController struct {
	runtimeLiaison *liaison.RuntimeLiaison
	inputReader    tkPresentation.ApiRequestInputReader
}

func NewRuntimeController(
	persistentDbService *internalDbInfra.PersistentDatabaseService,
	trailDbService *tkInfraDb.TrailDatabaseService,
) *RuntimeController {
	return &RuntimeController{
		runtimeLiaison: liaison.NewRuntimeLiaison(persistentDbService, trailDbService),
		inputReader:    tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *RuntimeController) ReadPhpConfigs(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.runtimeLiaison.ReadPhpConfigs(requestData),
	)
}

func (controller *RuntimeController) parsePhpModules(rawPhpModules any) (
	[]entity.PhpModule, []dto.PhpModuleParsingFailure,
) {
	modules := []entity.PhpModule{}
	parsingFailures := []dto.PhpModuleParsingFailure{}

	rawModulesSlice, isModuleList := rawPhpModules.([]any)
	if !isModuleList {
		rawSingleModule, isSingleModule := rawPhpModules.(map[string]any)
		if !isSingleModule {
			parsingFailures = append(
				parsingFailures,
				dto.PhpModuleParsingFailure{
					Index:  0,
					Reason: valueObject.NewFailureReason("InvalidPhpModulesStructure"),
				},
			)
			return modules, parsingFailures
		}
		rawModulesSlice = []any{rawSingleModule}
	}

	for moduleIndex, rawModule := range rawModulesSlice {
		failureIndex := uint(moduleIndex)

		rawModuleMap, isModuleObject := rawModule.(map[string]any)
		if !isModuleObject {
			parsingFailures = append(
				parsingFailures,
				dto.PhpModuleParsingFailure{
					Index:  failureIndex,
					Reason: valueObject.NewFailureReason("InvalidPhpModuleStructure"),
				},
			)
			continue
		}

		moduleName, nameErr := valueObject.NewPhpModuleName(rawModuleMap["name"])
		if nameErr != nil {
			parsingFailure := dto.PhpModuleParsingFailure{
				Index:  failureIndex,
				Reason: valueObject.NewFailureReason(nameErr.Error()),
			}
			moduleStatus, statusErr := tkVoUtil.InterfaceToBool(
				rawModuleMap["status"],
			)
			if statusErr == nil {
				parsingFailure.Status = &moduleStatus
			}
			parsingFailures = append(parsingFailures, parsingFailure)
			continue
		}

		moduleStatus, statusErr := tkVoUtil.InterfaceToBool(
			rawModuleMap["status"],
		)
		if statusErr != nil {
			parsingFailures = append(
				parsingFailures,
				dto.PhpModuleParsingFailure{
					Index:  failureIndex,
					Name:   &moduleName,
					Reason: valueObject.NewFailureReason("InvalidPhpModuleStatus"),
				},
			)
			continue
		}

		modules = append(modules, entity.NewPhpModule(moduleName, moduleStatus))
	}

	return modules, parsingFailures
}

func (controller *RuntimeController) parsePhpSettings(rawPhpSettings any) (
	[]entity.PhpSetting, error,
) {
	settings := []entity.PhpSetting{}

	rawSettingsSlice, assertOk := rawPhpSettings.([]any)
	if !assertOk {
		rawUniqueSetting, assertOk := rawPhpSettings.(map[string]any)
		if !assertOk {
			return settings, errors.New("InvalidPhpSettingsStructure")
		}
		rawSettingsSlice = []any{rawUniqueSetting}
	}

	for _, rawSetting := range rawSettingsSlice {
		rawSettingMap, assertOk := rawSetting.(map[string]any)
		if !assertOk {
			slog.Debug("PhpSettingIsNotAnInterface")
			continue
		}

		settingName, err := valueObject.NewPhpSettingName(rawSettingMap["name"])
		if err != nil {
			slog.Debug(
				"InvalidPhpSettingName", slog.Any("name", rawSettingMap["name"]),
			)
			continue
		}

		settingValue, err := valueObject.NewPhpSettingValue(rawSettingMap["value"])
		if err != nil {
			slog.Debug(
				"InvalidPhpSettingValue", slog.Any("value", rawSettingMap["value"]),
			)
			continue
		}

		settingType, _ := valueObject.NewPhpSettingType("text")

		settings = append(
			settings,
			entity.NewPhpSetting(
				settingName, settingType, settingValue, []valueObject.PhpSettingOption{},
			),
		)
	}

	return settings, nil
}

func (controller *RuntimeController) UpdatePhpConfigs(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if _, exists := requestData["modules"]; exists {
		phpModules, parsingFailures := controller.parsePhpModules(
			requestData["modules"],
		)
		requestData["modules"] = phpModules
		requestData["moduleParsingFailures"] = parsingFailures
	}

	if _, exists := requestData["settings"]; exists {
		phpSettings, err := controller.parsePhpSettings(requestData["settings"])
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err,
				),
			)
		}
		requestData["settings"] = phpSettings
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.runtimeLiaison.UpdatePhpConfigs(requestData, true),
	)
}

func (controller *RuntimeController) RunPhpCommand(echoContext echo.Context) error {
	requestData, err := controller.inputReader.Reader(echoContext)
	if err != nil {
		return err
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.runtimeLiaison.RunPhpCommand(requestData),
	)
}
