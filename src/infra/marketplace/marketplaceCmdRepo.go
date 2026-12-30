package marketplaceInfra

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/entity"
	"github.com/goinfinite/os/src/domain/valueObject"
	voHelper "github.com/goinfinite/os/src/domain/valueObject/helper"
	infraEnvs "github.com/goinfinite/os/src/infra/envs"
	infraHelper "github.com/goinfinite/os/src/infra/helper"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	dbModel "github.com/goinfinite/os/src/infra/internalDatabase/model"
	runtimeInfra "github.com/goinfinite/os/src/infra/runtime"
	servicesInfra "github.com/goinfinite/os/src/infra/services"
	vhostInfra "github.com/goinfinite/os/src/infra/vhost"
	tkDto "github.com/goinfinite/tk/src/domain/dto"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
	tkInfra "github.com/goinfinite/tk/src/infra"
	"github.com/google/uuid"
)

const installTempDirPath = "/app/marketplace-tmp"

type MarketplaceCmdRepo struct {
	persistentDbSvc      *internalDbInfra.PersistentDatabaseService
	marketplaceQueryRepo *MarketplaceQueryRepo
	mappingCmdRepo       *vhostInfra.MappingCmdRepo
	fileClerk            tkInfra.FileClerk
}

type marketplaceCmdStepType string

const (
	marketplaceCmdStepTypeInstall   marketplaceCmdStepType = "Install"
	marketplaceCmdStepTypeUninstall marketplaceCmdStepType = "Uninstall"
)

func NewMarketplaceCmdRepo(
	persistentDbSvc *internalDbInfra.PersistentDatabaseService,
) *MarketplaceCmdRepo {
	return &MarketplaceCmdRepo{
		persistentDbSvc:      persistentDbSvc,
		marketplaceQueryRepo: NewMarketplaceQueryRepo(persistentDbSvc),
		mappingCmdRepo:       vhostInfra.NewMappingCmdRepo(persistentDbSvc),
		fileClerk:            tkInfra.FileClerk{},
	}
}

func (repo *MarketplaceCmdRepo) installServices(
	vhostName tkValueObject.Fqdn,
	aliasesHostnames []tkValueObject.Fqdn,
	services []valueObject.ServiceNameWithVersion,
	operatorAccountId tkValueObject.AccountId,
	operatorIpAddress tkValueObject.IpAddress,
) error {
	servicesQueryRepo := servicesInfra.NewServicesQueryRepo(repo.persistentDbSvc)
	serviceCmdRepo := servicesInfra.NewServicesCmdRepo(repo.persistentDbSvc)

	shouldCreatePhpVirtualHost := false
	for _, serviceWithVersion := range services {
		if serviceWithVersion.Name == valueObject.ServiceNamePhpWebServer {
			shouldCreatePhpVirtualHost = true
		}

		_, err := servicesQueryRepo.ReadFirstInstalledItem(
			dto.ReadFirstInstalledServiceItemsRequest{
				ServiceName: &serviceWithVersion.Name,
			},
		)
		if err != nil && !errors.Is(err, servicesInfra.ErrInstalledServiceNotFound) {
			return errors.New("ReadFirstInstalledItemError: " + err.Error())
		}

		if err == nil {
			continue
		}

		_, err = serviceCmdRepo.CreateInstallable(dto.CreateInstallableService{
			Name:              serviceWithVersion.Name,
			Version:           serviceWithVersion.Version,
			OperatorAccountId: operatorAccountId,
			OperatorIpAddress: operatorIpAddress,
		})
		if err != nil {
			return errors.New("InstallRequiredServiceError: " + err.Error())
		}
	}

	if shouldCreatePhpVirtualHost {
		runtimeCmdRepo := runtimeInfra.NewRuntimeCmdRepo(repo.persistentDbSvc)
		return runtimeCmdRepo.CreatePhpVirtualHost(vhostName, aliasesHostnames)
	}

	return nil
}

func (repo *MarketplaceCmdRepo) parseSystemDataFields(
	itemName valueObject.MarketplaceItemName,
	itemType valueObject.MarketplaceItemType,
	installDir tkValueObject.UnixAbsoluteFilePath,
	installUrlPath valueObject.UrlPath,
	installHostname tkValueObject.Fqdn,
	installUuid valueObject.MarketplaceInstalledItemUuid,
) (systemDataFields []valueObject.MarketplaceInstallableItemDataField) {
	synthesizer := tkInfra.Synthesizer{}
	dataMap := map[string]string{
		"installDirectory":                 installDir.String(),
		"installUrlPath":                   installUrlPath.String(),
		"installHostname":                  installHostname.String(),
		"installUuid":                      installUuid.String(),
		"installTempDir":                   installTempDirPath,
		"installRandomPassword":            synthesizer.PasswordFactory(16, false),
		"installRandomPasswordWithSymbols": synthesizer.PasswordFactory(16, true),
	}

	itemNameStr := strings.ToLower(itemName.String())
	catalogAssetsDirPath := fmt.Sprintf(
		"%s/%s/%s/assets", infraEnvs.MarketplaceCatalogItemsDir,
		itemType.String(), itemNameStr,
	)
	dataMap["marketplaceCatalogItemAssetsDirPath"] = catalogAssetsDirPath

	for key, value := range dataMap {
		dataFieldKey, _ := valueObject.NewDataFieldName(key)
		dataFieldValue, _ := valueObject.NewDataFieldValue(value)
		dataField := valueObject.NewMarketplaceInstallableItemDataField(
			dataFieldKey, dataFieldValue,
		)
		systemDataFields = append(systemDataFields, dataField)
	}

	return systemDataFields
}

func (repo *MarketplaceCmdRepo) interpolateMissingOptionalDataFields(
	receivedDataFields []valueObject.MarketplaceInstallableItemDataField,
	catalogDataFields []valueObject.MarketplaceCatalogItemDataField,
) (missingDataFields []valueObject.MarketplaceInstallableItemDataField, err error) {
	receivedDataFieldsNames := map[string]any{}
	for _, receivedDataField := range receivedDataFields {
		receivedDataFieldsNames[receivedDataField.Name.String()] = nil
	}

	for _, catalogDataField := range catalogDataFields {
		if catalogDataField.IsRequired {
			continue
		}

		catalogDataFieldNameStr := catalogDataField.Name.String()
		_, alreadyFilled := receivedDataFieldsNames[catalogDataFieldNameStr]
		if alreadyFilled {
			continue
		}

		missingDataField := valueObject.NewMarketplaceInstallableItemDataField(
			catalogDataField.Name, *catalogDataField.DefaultValue,
		)
		missingDataFields = append(missingDataFields, missingDataField)
	}

	return missingDataFields, nil
}

func (repo *MarketplaceCmdRepo) replaceCmdStepsPlaceholders(
	cmdSteps []tkValueObject.UnixCommand,
	dataFields []valueObject.MarketplaceInstallableItemDataField,
) (cmdStepsWithDataFields []tkValueObject.UnixCommand, err error) {
	dataFieldsMap := map[string]string{}
	for _, dataField := range dataFields {
		dataFieldKeyStr := dataField.Name.String()
		dataFieldsMap[dataFieldKeyStr] = dataField.Value.String()
	}

	for _, cmdStep := range cmdSteps {
		cmdStepStr := cmdStep.String()
		cmdStepDataFieldPlaceholders := infraHelper.ReadAllRegexGroupMatches(
			cmdStepStr, `%(\w{1,256})%`,
		)

		for _, cmdStepDataPlaceholder := range cmdStepDataFieldPlaceholders {
			dataFieldValue, exists := dataFieldsMap[cmdStepDataPlaceholder]
			if !exists {
				slog.Debug(
					"MissingDataField",
					slog.String("dataField", cmdStepDataPlaceholder),
				)
				dataFieldValue = ""
			}

			printableDataFieldValue := tkInfra.ShellEscape{}.StripUnsafe(dataFieldValue)

			cmdStepWithDataFieldStr := strings.ReplaceAll(
				cmdStepStr, "%"+cmdStepDataPlaceholder+"%", printableDataFieldValue,
			)
			cmdStepStr = cmdStepWithDataFieldStr
		}

		cmdStepWithDataField, _ := tkValueObject.NewUnixCommand(cmdStepStr)
		cmdStepsWithDataFields = append(cmdStepsWithDataFields, cmdStepWithDataField)
	}

	return cmdStepsWithDataFields, nil
}

func (repo *MarketplaceCmdRepo) runCmdSteps(
	stepsType marketplaceCmdStepType,
	steps []tkValueObject.UnixCommand,
	totalExecTimeoutSecs tkValueObject.UnixTime,
) error {
	if len(steps) == 0 {
		return nil
	}
	stepsTypeStr := string(stepsType)

	totalExecTimeoutSecsUint := uint64(totalExecTimeoutSecs.Int64())
	shellSettings := tkInfra.ShellSettings{
		ShouldUseSubShell:    true,
		ExecutionTimeoutSecs: totalExecTimeoutSecsUint,
	}

	totalExecRemainingTime := totalExecTimeoutSecsUint
	for stepIndex, step := range steps {
		stepStr := step.String()

		slog.Debug("Running"+stepsTypeStr+"Step", slog.String("step", stepStr))

		shellSettings.Command = stepStr

		stepExecTimeStart := time.Now()
		stepOutput, err := tkInfra.NewShell(shellSettings).Run()
		if err != nil {
			errorMessage := stepOutput + " | " + err.Error()
			if strings.Contains(err.Error(), "CommandDeadlineExceeded") {
				errorMessage = "MarketplaceItem" + stepsTypeStr + "TimeoutExceeded"
			}

			return fmt.Errorf(
				"%sCmdStepError (%s): %s",
				stepsTypeStr, strconv.Itoa(stepIndex), errorMessage,
			)
		}

		stepExecElapsedTimeSecs := uint64(time.Since(stepExecTimeStart).Seconds())
		totalExecRemainingTime = totalExecRemainingTime - stepExecElapsedTimeSecs
		if totalExecRemainingTime == 0 {
			return errors.New("MarketplaceItem" + stepsTypeStr + "TimeoutExceeded")
		}

		shellSettings.ExecutionTimeoutSecs = totalExecRemainingTime
	}

	return nil
}

func (repo *MarketplaceCmdRepo) updateFilesPrivileges(
	targetDir tkValueObject.UnixAbsoluteFilePath,
) error {
	targetDirStr := targetDir.String()

	chownRecursively := true
	chownSymlinksToo := true
	err := infraHelper.PathOwnership{}.UpdateForWebServerUse(
		targetDirStr, chownRecursively, chownSymlinksToo,
	)
	if err != nil {
		return errors.New("ChownError (" + targetDirStr + "): " + err.Error())
	}

	dirDefaultPermissions := valueObject.NewUnixDirDefaultPermissions()
	fileDefaultPermissions := valueObject.NewUnixFileDefaultPermissions()

	updatePrivilegesCmd := fmt.Sprintf(
		"find %s -type d -exec chmod %s {} \\; && find %s -type f -exec chmod %s {} \\;",
		targetDirStr, dirDefaultPermissions.String(), targetDirStr,
		fileDefaultPermissions.String(),
	)
	_, err = tkInfra.NewShell(tkInfra.ShellSettings{
		Command:           updatePrivilegesCmd,
		ShouldUseSubShell: true,
	}).Run()
	if err != nil {
		return errors.New("ChmodError (" + targetDirStr + "): " + err.Error())
	}

	return nil
}

func (repo *MarketplaceCmdRepo) updateMappingsBase(
	catalogMappings []valueObject.MarketplaceItemMapping,
	installUrlPath valueObject.UrlPath,
) []valueObject.MarketplaceItemMapping {
	installUrlPathStr := installUrlPath.String()

	for mappingIndex, catalogMapping := range catalogMappings {
		pathStr := catalogMapping.Path.String()
		if installUrlPathStr == pathStr {
			continue
		}
		if pathStr == "/" {
			pathStr = ""
		}

		rawUpdatedPath := installUrlPathStr + pathStr
		updatedPath, err := valueObject.NewMappingPath(rawUpdatedPath)
		if err != nil {
			slog.Debug(
				err.Error(),
				slog.Int("index", mappingIndex),
				slog.String("path", rawUpdatedPath),
			)
			continue
		}

		catalogMappings[mappingIndex].Path = updatedPath
	}

	return catalogMappings
}

func (repo *MarketplaceCmdRepo) createMappings(
	hostname tkValueObject.Fqdn,
	catalogMappings []valueObject.MarketplaceItemMapping,
	operatorAccountId tkValueObject.AccountId,
	operatorIpAddress tkValueObject.IpAddress,
) (mappingIds []valueObject.MappingId, err error) {
	mappingQueryRepo := vhostInfra.NewMappingQueryRepo(repo.persistentDbSvc)
	mappingsReadResponse, err := mappingQueryRepo.Read(dto.ReadMappingsRequest{
		Pagination: tkDto.PaginationUnpaginated,
		Hostname:   &hostname,
	})
	if err != nil {
		return mappingIds, err
	}

	currentMappingsContentHashMap := map[string]entity.Mapping{}
	for _, currentMapping := range mappingsReadResponse.Mappings {
		contentHash := voHelper.StrongStringShortHasher(
			currentMapping.Hostname.String() +
				currentMapping.Path.String() +
				currentMapping.MatchPattern.String() +
				currentMapping.TargetType.String(),
		)

		currentMappingsContentHashMap[contentHash] = currentMapping
	}

	for _, itemMappingVo := range catalogMappings {
		contentHash := voHelper.StrongStringShortHasher(
			hostname.String() + itemMappingVo.Path.String() + itemMappingVo.MatchPattern.String() +
				itemMappingVo.TargetType.String(),
		)
		currentMapping, alreadyExists := currentMappingsContentHashMap[contentHash]
		if alreadyExists {
			mappingIds = append(mappingIds, currentMapping.Id)
			continue
		}

		createDto := dto.NewCreateMapping(
			hostname, itemMappingVo.Path, itemMappingVo.MatchPattern, itemMappingVo.TargetType,
			itemMappingVo.TargetValue, itemMappingVo.TargetHttpResponseCode,
			itemMappingVo.ShouldUpgradeInsecureRequests, nil, operatorAccountId, operatorIpAddress,
		)

		mappingId, err := repo.mappingCmdRepo.Create(createDto)
		if err != nil {
			slog.Debug("CreateItemMappingError", slog.String("err", err.Error()))
			continue
		}

		mappingIds = append(mappingIds, mappingId)
	}

	return mappingIds, nil
}

func (repo *MarketplaceCmdRepo) persistInstalledItem(
	catalogItem entity.MarketplaceCatalogItem,
	hostname tkValueObject.Fqdn,
	installUrlPath valueObject.UrlPath,
	installDir tkValueObject.UnixAbsoluteFilePath,
	installUuid valueObject.MarketplaceInstalledItemUuid,
	mappingsId []valueObject.MappingId,
) error {
	servicesList := []string{}
	for _, service := range catalogItem.Services {
		servicesList = append(servicesList, service.String())
	}
	servicesListStr := strings.Join(servicesList, ",")

	mappingModels := []dbModel.Mapping{}
	for _, mappingId := range mappingsId {
		mappingModel := dbModel.Mapping{ID: mappingId.Uint64()}
		mappingModels = append(mappingModels, mappingModel)
	}

	firstCatalogItemSlug := catalogItem.Slugs[0]
	installedItemModel := dbModel.MarketplaceInstalledItem{
		Name:             catalogItem.Name.String(),
		Hostname:         hostname.String(),
		Type:             catalogItem.Type.String(),
		UrlPath:          installUrlPath.String(),
		InstallDirectory: installDir.String(),
		InstallUuid:      installUuid.String(),
		Services:         servicesListStr,
		Mappings:         mappingModels,
		AvatarUrl:        catalogItem.AvatarUrl.String(),
		Slug:             firstCatalogItemSlug.String(),
	}

	return repo.persistentDbSvc.Handler.Create(&installedItemModel).Error
}

func (repo *MarketplaceCmdRepo) InstallItem(
	installDto dto.InstallMarketplaceCatalogItem,
) error {
	if installDto.Id == nil && installDto.Slug == nil {
		return errors.New("CatalogIdOrSlugMustBeProvided")
	}

	catalogItem, err := repo.marketplaceQueryRepo.ReadFirstCatalogItem(
		dto.ReadMarketplaceCatalogItemsRequest{
			MarketplaceCatalogItemId:   installDto.Id,
			MarketplaceCatalogItemSlug: installDto.Slug,
		},
	)
	if err != nil {
		return errors.New("MarketplaceCatalogItemNotFound")
	}

	vhostQueryRepo := vhostInfra.NewVirtualHostQueryRepo(repo.persistentDbSvc)
	vhostEntity, err := vhostQueryRepo.ReadFirst(dto.ReadVirtualHostsRequest{
		Hostname: &installDto.Hostname,
	})
	if err != nil {
		return err
	}

	err = repo.installServices(
		installDto.Hostname, vhostEntity.AliasesHostnames,
		catalogItem.Services, installDto.OperatorAccountId,
		installDto.OperatorIpAddress,
	)
	if err != nil {
		return err
	}

	installUrlPath, _ := valueObject.NewUrlPath("/")
	if installDto.UrlPath != nil {
		installUrlPath = *installDto.UrlPath
	}

	installDirStr := vhostEntity.RootDirectory.String() + installUrlPath.RemoveTrailingSlash()
	installDir, err := tkValueObject.NewUnixAbsoluteFilePath(installDirStr, false)
	if err != nil {
		return errors.New("DefineInstallDirectoryError: " + err.Error())
	}
	installDirStr = installDir.String()
	if installDirStr == infraEnvs.PrimaryVirtualHostPublicDir {
		err := infraHelper.BackupPrimaryIndexFile()
		if err != nil {
			return err
		}
	}

	rawInstallUuid := uuid.New().String()[:16]
	rawInstallUuidNoHyphens := strings.ReplaceAll(rawInstallUuid, "-", "")
	installUuid, err := valueObject.NewMarketplaceInstalledItemUuid(rawInstallUuidNoHyphens)
	if err != nil {
		return err
	}

	systemDataFields := repo.parseSystemDataFields(
		catalogItem.Name, catalogItem.Type, installDir, installUrlPath,
		installDto.Hostname, installUuid,
	)
	receivedDataFields := slices.Concat(installDto.DataFields, systemDataFields)

	optionalFieldsWithDefaultValues, err := repo.interpolateMissingOptionalDataFields(
		receivedDataFields, catalogItem.DataFields,
	)
	if err != nil {
		return err
	}
	receivedDataFields = slices.Concat(receivedDataFields, optionalFieldsWithDefaultValues)

	err = repo.fileClerk.CreateDir(installDirStr)
	if err != nil {
		return errors.New("CreateInstallDirectoryError: " + err.Error())
	}

	err = repo.fileClerk.CreateDir(installTempDirPath)
	if err != nil {
		return errors.New("CreateTmpDirectoryError: " + err.Error())
	}

	usableInstallCmdSteps, err := repo.replaceCmdStepsPlaceholders(
		catalogItem.InstallCmdSteps, receivedDataFields,
	)
	if err != nil {
		return errors.New("ParseCmdStepWithDataFieldsError: " + err.Error())
	}

	err = repo.runCmdSteps(
		marketplaceCmdStepTypeInstall,
		usableInstallCmdSteps, catalogItem.InstallTimeoutSecs,
	)
	if err != nil {
		return err
	}

	_, err = tkInfra.NewShell(tkInfra.ShellSettings{
		Command: "rm",
		Args:    []string{"-rf", installTempDirPath},
	}).Run()
	if err != nil {
		return errors.New("DeleteTmpDirectoryError: " + err.Error())
	}

	err = repo.updateFilesPrivileges(installDir)
	if err != nil {
		return errors.New("UpdateFilesPrivilegesError: " + err.Error())
	}

	isRootDirectory := installDir.String() == vhostEntity.RootDirectory.String()
	if !isRootDirectory {
		catalogItem.Mappings = repo.updateMappingsBase(
			catalogItem.Mappings, installUrlPath,
		)
	}

	mappingIds, err := repo.createMappings(
		installDto.Hostname, catalogItem.Mappings, installDto.OperatorAccountId,
		installDto.OperatorIpAddress,
	)
	if err != nil {
		return err
	}

	err = repo.persistInstalledItem(
		catalogItem, installDto.Hostname, installUrlPath, installDir, installUuid,
		mappingIds,
	)
	if err != nil {
		return errors.New("PersistInstalledItemError: " + err.Error())
	}

	for _, mappingId := range mappingIds {
		err = repo.mappingCmdRepo.UpdateMarketplaceItem(mappingId, catalogItem.Name)
		if err != nil {
			slog.Debug(
				"UpdateMappingItemNameError",
				slog.String("mappingId", mappingId.String()),
				slog.String("err", err.Error()),
			)
			continue
		}
	}

	return nil
}

func (repo *MarketplaceCmdRepo) moveSelectedFiles(
	sourceDir tkValueObject.UnixAbsoluteFilePath,
	targetDir tkValueObject.UnixAbsoluteFilePath,
	fileNames []tkValueObject.UnixFileName,
	keepOnlySelectedInstead bool,
) error {
	var fileNamesFilterParams strings.Builder
	fileNamesFilterParams.WriteString("-name \"")
	fileNamesFilterParams.WriteString(fileNames[0].String())
	fileNamesFilterParams.WriteString("\"")
	for _, fileToIgnore := range fileNames[1:] {
		fileNamesFilterParams.WriteString(" -o -name \"")
		fileNamesFilterParams.WriteString(fileToIgnore.String())
		fileNamesFilterParams.WriteString("\"")
	}

	findCmdFlags := []string{"-mindepth 1", "-maxdepth 1"}
	if keepOnlySelectedInstead {
		findCmdFlags = append(findCmdFlags, "-not")
	}
	findCmdFlagsStr := strings.Join(findCmdFlags, " ")

	moveCmd := fmt.Sprintf(
		"find %s/ %s \\( %s \\) -exec mv -t %s {} +",
		sourceDir.String(), findCmdFlagsStr, fileNamesFilterParams.String(), targetDir.String(),
	)
	_, err := tkInfra.NewShell(tkInfra.ShellSettings{
		Command:           moveCmd,
		ShouldUseSubShell: true,
	}).Run()
	return err
}

func (repo *MarketplaceCmdRepo) uninstallSymlinkFilesDelete(
	installedItem entity.MarketplaceInstalledItem,
	catalogItem entity.MarketplaceCatalogItem,
	softDeleteDestDirPath tkValueObject.UnixAbsoluteFilePath,
) error {
	itemHostnameStr := installedItem.Hostname.String()
	unfamiliarFilesBackupDir, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/"+itemHostnameStr+"-unfamiliar-files-backup", false,
	)
	if err != nil {
		return err
	}

	unfamiliarFilesBackupDirStr := unfamiliarFilesBackupDir.String()
	err = repo.fileClerk.CreateDir(unfamiliarFilesBackupDirStr)
	if err != nil {
		return errors.New("CreateUnfamiliarFilesBackupDirError: " + err.Error())
	}

	keepOnlySelectedInstead := true
	err = repo.moveSelectedFiles(
		installedItem.InstallDirectory, unfamiliarFilesBackupDir,
		catalogItem.UninstallFileNames, keepOnlySelectedInstead,
	)
	if err != nil {
		return errors.New("TemporarilyMoveUnfamiliarFilesError: " + err.Error())
	}

	rawInstalledItemRealRootDirPath := fmt.Sprintf(
		"/app/%s-%s-%s",
		installedItem.Slug.String(), itemHostnameStr, installedItem.InstallUuid.String(),
	)
	installedItemRealRootDirPath, err := tkValueObject.NewUnixAbsoluteFilePath(
		rawInstalledItemRealRootDirPath, false,
	)
	if err != nil {
		return err
	}
	installedItemRealRootDirPathStr := installedItemRealRootDirPath.String()

	softDeleteCmd := "mv " + installedItemRealRootDirPathStr + "/* " + softDeleteDestDirPath.String()
	_, err = tkInfra.NewShell(tkInfra.ShellSettings{
		Command:           softDeleteCmd,
		ShouldUseSubShell: true,
	}).Run()
	if err != nil {
		return errors.New("SoftDeleteItemFilesError: " + err.Error())
	}

	err = repo.updateFilesPrivileges(softDeleteDestDirPath)
	if err != nil {
		return errors.New("UpdateSoftDeleteDirPrivilegesError: " + err.Error())
	}

	_, err = tkInfra.NewShell(tkInfra.ShellSettings{
		Command:           "rm -rf " + installedItemRealRootDirPathStr,
		ShouldUseSubShell: true,
	}).Run()
	if err != nil {
		return errors.New("DeleteItemRealRootPathError: " + err.Error())
	}

	itemAliasesRootDirStr := installedItem.InstallDirectory.String()
	_, err = tkInfra.NewShell(tkInfra.ShellSettings{
		Command:           "rm -rf " + itemAliasesRootDirStr,
		ShouldUseSubShell: true,
	}).Run()
	if err != nil {
		return errors.New("DeleteItemAliasesRootDirError: " + err.Error())
	}

	err = repo.fileClerk.CreateDir(itemAliasesRootDirStr)
	if err != nil {
		return errors.New("RecreateItemAliasesRootDirAsRealDirError: " + err.Error())
	}

	keepOnlySelectedInstead = true
	err = repo.moveSelectedFiles(
		unfamiliarFilesBackupDir, installedItem.InstallDirectory,
		catalogItem.UninstallFileNames, keepOnlySelectedInstead,
	)
	if err != nil {
		return errors.New("RestoreUnfamiliarFilesError: " + err.Error())
	}

	_, err = tkInfra.NewShell(tkInfra.ShellSettings{
		Command:           "rm -rf " + unfamiliarFilesBackupDirStr,
		ShouldUseSubShell: true,
	}).Run()
	if err != nil {
		return errors.New("DeleteUnfamiliarFilesBackupDirError: " + err.Error())
	}

	return nil
}

func (repo *MarketplaceCmdRepo) uninstallFilesDelete(
	installedItem entity.MarketplaceInstalledItem,
	catalogItem entity.MarketplaceCatalogItem,
) error {
	if len(catalogItem.UninstallFileNames) == 0 {
		return nil
	}

	rawSoftDeleteDestDirPath := fmt.Sprintf(
		"%s/%s-%s-%s",
		valueObject.UnixFilePathTrashDir.String(), installedItem.Slug.String(),
		installedItem.Hostname.String(), installedItem.InstallUuid.String(),
	)
	softDeleteDestDirPath, err := tkValueObject.NewUnixAbsoluteFilePath(rawSoftDeleteDestDirPath, false)
	if err != nil {
		return err
	}

	err = repo.fileClerk.CreateDir(softDeleteDestDirPath.String())
	if err != nil {
		return errors.New("CreateSoftDeleteDirError: " + err.Error())
	}

	if repo.fileClerk.IsSymlink(installedItem.InstallDirectory.String()) {
		return repo.uninstallSymlinkFilesDelete(
			installedItem, catalogItem, softDeleteDestDirPath,
		)
	}

	keepOnlySelectedInstead := false
	err = repo.moveSelectedFiles(
		installedItem.InstallDirectory, softDeleteDestDirPath,
		catalogItem.UninstallFileNames, keepOnlySelectedInstead,
	)
	if err != nil {
		return errors.New("SoftDeleteItemFilesError: " + err.Error())
	}

	err = repo.updateFilesPrivileges(softDeleteDestDirPath)
	if err != nil {
		return errors.New("UpdateSoftDeleteDirPrivilegesError: " + err.Error())
	}

	if installedItem.InstallDirectory.String() == infraEnvs.PrimaryVirtualHostPublicDir {
		err := infraHelper.RestorePrimaryIndexFile()
		if err != nil {
			return err
		}
	}

	return nil
}

func (repo *MarketplaceCmdRepo) UninstallItem(
	deleteDto dto.DeleteMarketplaceInstalledItem,
) error {
	installedItem, err := repo.marketplaceQueryRepo.ReadFirstInstalledItem(
		dto.ReadMarketplaceInstalledItemsRequest{
			MarketplaceInstalledItemId: &deleteDto.InstalledId,
		},
	)
	if err != nil {
		return errors.New("ReadMarketplaceInstalledItemError: " + err.Error())
	}

	catalogItem, err := repo.marketplaceQueryRepo.ReadFirstCatalogItem(
		dto.ReadMarketplaceCatalogItemsRequest{
			MarketplaceCatalogItemSlug: &installedItem.Slug,
		},
	)
	if err != nil {
		return errors.New("ReadMarketplaceCatalogItemError: " + err.Error())
	}

	err = repo.uninstallFilesDelete(installedItem, catalogItem)
	if err != nil {
		return err
	}

	systemDataFields := repo.parseSystemDataFields(
		installedItem.Name, installedItem.Type, installedItem.InstallDirectory,
		installedItem.UrlPath, installedItem.Hostname, installedItem.InstallUuid,
	)
	usableInstallCmdSteps, err := repo.replaceCmdStepsPlaceholders(
		catalogItem.UninstallCmdSteps, systemDataFields,
	)
	if err != nil {
		return errors.New("ParseCmdStepWithDataFieldsError: " + err.Error())
	}

	err = repo.runCmdSteps(
		marketplaceCmdStepTypeUninstall,
		usableInstallCmdSteps, catalogItem.UninstallTimeoutSecs,
	)
	if err != nil {
		return err
	}

	marketplaceInstalledItemModel := dbModel.MarketplaceInstalledItem{
		ID: deleteDto.InstalledId.Uint16(),
	}
	return repo.persistentDbSvc.Handler.Delete(&marketplaceInstalledItemModel).Error
}

func (repo *MarketplaceCmdRepo) RefreshCatalogItems() error {
	_, err := os.Stat(infraEnvs.MarketplaceCatalogItemsDir)
	if err != nil {
		if !os.IsNotExist(err) {
			return err
		}

		repoCloneCmd := fmt.Sprintf(
			"cd %s; git clone --single-branch --branch %s %s marketplace",
			infraEnvs.InfiniteOsMainDir, infraEnvs.MarketplaceCatalogItemsRepoBranch,
			infraEnvs.MarketplaceCatalogItemsRepoUrl,
		)
		_, err = tkInfra.NewShell(tkInfra.ShellSettings{
			Command:           repoCloneCmd,
			ShouldUseSubShell: true,
		}).Run()
		if err != nil {
			return errors.New("CloneMarketplaceItemsRepoError: " + err.Error())
		}
	}

	_, err = tkInfra.NewShell(tkInfra.ShellSettings{
		Command: "cd " + infraEnvs.MarketplaceCatalogItemsDir + ";" +
			"git clean -f -d; git reset --hard HEAD; git pull",
		ShouldUseSubShell: true,
	}).Run()
	return err
}
