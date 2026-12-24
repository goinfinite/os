package apiController

import (
	"log/slog"
	"strings"
	"time"

	"github.com/goinfinite/os/src/domain/useCase"
	"github.com/goinfinite/os/src/domain/valueObject"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	marketplaceInfra "github.com/goinfinite/os/src/infra/marketplace"
	"github.com/goinfinite/os/src/presentation/liaison"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type MarketplaceController struct {
	marketplaceLiaison *liaison.MarketplaceLiaison
	persistentDbSvc    *internalDbInfra.PersistentDatabaseService
	inputReader        tkPresentation.ApiRequestInputReader
}

func NewMarketplaceController(
	persistentDbSvc *internalDbInfra.PersistentDatabaseService,
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) *MarketplaceController {
	return &MarketplaceController{
		marketplaceLiaison: liaison.NewMarketplaceLiaison(persistentDbSvc, trailDbSvc),
		persistentDbSvc:    persistentDbSvc,
		inputReader:        tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *MarketplaceController) ReadCatalog(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.marketplaceLiaison.ReadCatalog(requestData),
	)
}

func (controller *MarketplaceController) transformDataFieldsIntoMap(
	rawDataFields string,
) []map[string]any {
	dataFieldsMapSlice := []map[string]any{}
	if len(rawDataFields) == 0 {
		return dataFieldsMapSlice
	}

	for rawDataField := range strings.SplitSeq(rawDataFields, ";") {
		rawDataFieldParts := strings.Split(rawDataField, ":")
		if len(rawDataFieldParts) != 2 {
			slog.Debug(
				"InvalidDataFieldStringStructure",
				slog.String("rawDataField", rawDataField),
			)
			continue
		}

		dataFieldMap := map[string]any{
			"name":  rawDataFieldParts[0],
			"value": rawDataFieldParts[1],
		}
		dataFieldsMapSlice = append(dataFieldsMapSlice, dataFieldMap)
	}

	return dataFieldsMapSlice
}

// DataFields has multiple possible structures which this parser can handle:
// "dataFieldName:dataFieldValue;dataFieldName:dataFieldValue" (string slice, semicolon separated items)
// { "dataFieldName": "dataFieldValue" } (map[string]any)
// [{ "dataFieldName": "dataFieldValue" }] (map[string]any slice)
func (controller *MarketplaceController) parseDataFields(
	dataFieldsAsUnknownType any,
) []valueObject.MarketplaceInstallableItemDataField {
	dataFields := []valueObject.MarketplaceInstallableItemDataField{}

	rawDataFieldsSlice := []any{}
	switch dataFieldsValues := dataFieldsAsUnknownType.(type) {
	case map[string]any:
		rawDataFieldsSlice = []any{dataFieldsValues}
	case string:
		dataFieldsMaps := controller.transformDataFieldsIntoMap(dataFieldsValues)
		for _, dataFieldMap := range dataFieldsMaps {
			rawDataFieldsSlice = append(rawDataFieldsSlice, dataFieldMap)
		}
	case []any:
		rawDataFieldsSlice = dataFieldsValues
	}

	for index, rawDataField := range rawDataFieldsSlice {
		rawDataFieldMap, assertOk := rawDataField.(map[string]any)
		if !assertOk {
			slog.Debug("InvalidDataFieldStructure", slog.Any("fieldIndex", index))
			continue
		}

		fieldName, err := valueObject.NewDataFieldName(rawDataFieldMap["name"])
		if err != nil {
			slog.Debug(err.Error(), slog.Any("fieldIndex", index))
			continue
		}

		fieldValue, err := valueObject.NewDataFieldValue(rawDataFieldMap["value"])
		if err != nil {
			slog.Debug(err.Error(), slog.Any("fieldName", fieldName.String()))
			continue
		}

		dataField := valueObject.NewMarketplaceInstallableItemDataField(
			fieldName, fieldValue,
		)
		dataFields = append(dataFields, dataField)
	}

	return dataFields
}

func (controller *MarketplaceController) InstallCatalogItem(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	possibleUrlPathKeys := []string{"urlPath", "directory", "installDirectory"}
	for _, key := range possibleUrlPathKeys {
		if requestData[key] == nil {
			continue
		}

		requestData["urlPath"] = requestData[key]
		break
	}

	if requestData["dataFields"] != nil {
		requestData["dataFields"] = controller.parseDataFields(
			requestData["dataFields"],
		)
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.marketplaceLiaison.InstallCatalogItem(requestData, true),
	)
}

func (controller *MarketplaceController) ReadInstalledItems(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.marketplaceLiaison.ReadInstalledItems(requestData),
	)
}

func (controller *MarketplaceController) DeleteInstalledItem(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.marketplaceLiaison.DeleteInstalledItem(requestData, true),
	)
}

func (controller *MarketplaceController) AutoRefreshMarketplaceCatalogItems() {
	refreshIntervalHours := 24 / useCase.RefreshMarketplaceCatalogItemsAmountPerDay

	taskInterval := time.Duration(refreshIntervalHours) * time.Hour
	timer := time.NewTicker(taskInterval)
	defer timer.Stop()

	marketplaceCmdRepo := marketplaceInfra.NewMarketplaceCmdRepo(
		controller.persistentDbSvc,
	)
	for range timer.C {
		useCase.RefreshMarketplaceCatalogItems(marketplaceCmdRepo)
	}
}
