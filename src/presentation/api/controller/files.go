package apiController

import (
	"errors"
	"log/slog"
	"mime/multipart"

	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/useCase"
	"github.com/goinfinite/os/src/domain/valueObject"
	filesInfra "github.com/goinfinite/os/src/infra/files"
	sharedHelper "github.com/goinfinite/os/src/presentation/shared/helper"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
	tkVoUtil "github.com/goinfinite/tk/src/domain/valueObject/util"
	tkInfraActivityRecord "github.com/goinfinite/tk/src/infra/activityRecord"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type FilesController struct {
	filesQueryRepo        *filesInfra.FilesQueryRepo
	filesCmdRepo          *filesInfra.FilesCmdRepo
	activityRecordCmdRepo *tkInfraActivityRecord.ActivityRecordCmdRepo
	inputReader           tkPresentation.ApiRequestInputReader
}

func NewFilesController(
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) *FilesController {
	return &FilesController{
		filesQueryRepo:        &filesInfra.FilesQueryRepo{},
		filesCmdRepo:          filesInfra.NewFilesCmdRepo(),
		activityRecordCmdRepo: tkInfraActivityRecord.NewActivityRecordCmdRepo(trailDbSvc),
		inputReader:           tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *FilesController) Read(echoContext echo.Context) error {
	requiredParams := []string{"sourcePath"}
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}
	err := tkPresentation.RequiredParamsInspector(
		requestData, requiredParams,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	sourcePath, err := tkValueObject.NewUnixAbsoluteFilePath(requestData["sourcePath"], false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	shouldIncludeFileTree := false
	if requestData["shouldIncludeFileTree"] != nil {
		shouldIncludeFileTree, err = tkVoUtil.InterfaceToBool(
			requestData["shouldIncludeFileTree"],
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

	readFilesRequestDto := dto.ReadFilesRequest{
		SourcePath:            sourcePath,
		ShouldIncludeFileTree: &shouldIncludeFileTree,
	}

	filesList, err := useCase.ReadFiles(controller.filesQueryRepo, readFilesRequestDto)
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
			tkPresentation.LiaisonResponseStatusSuccess, filesList,
		),
	)
}

func (controller *FilesController) Create(echoContext echo.Context) error {
	requiredParams := []string{"filePath"}
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}
	err := tkPresentation.RequiredParamsInspector(
		requestData, requiredParams,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	filePath, err := tkValueObject.NewUnixAbsoluteFilePath(requestData["filePath"], false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	fileType := tkValueObject.MimeTypeGeneric
	if requestData["mimeType"] != nil {
		fileType, err = tkValueObject.NewMimeType(requestData["mimeType"])
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}

		if fileType != tkValueObject.MimeTypeDirectory {
			fileType = tkValueObject.MimeTypeGeneric
		}
	}

	successResponse := "FileCreated"

	filePermissions := valueObject.NewUnixFileDefaultPermissions()
	if fileType.IsDir() {
		filePermissions = valueObject.NewUnixDirDefaultPermissions()
		successResponse = "DirectoryCreated"
	}

	if requestData["permissions"] != nil {
		filePermissions, err = valueObject.NewUnixFilePermissions(
			requestData["permissions"],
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

	rawAccountId := requestData["operatorAccountId"]
	if rawAccountId == nil {
		rawAccountId = echoContext.Get("operatorAccountId")
	}
	operatorAccountId, err := tkValueObject.NewAccountId(rawAccountId)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	operatorIpAddress, err := tkValueObject.NewIpAddress(
		requestData["operatorIpAddress"],
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	createDto := dto.NewCreateUnixFile(
		filePath, &filePermissions, fileType, operatorAccountId, operatorIpAddress,
	)

	err = useCase.CreateUnixFile(
		controller.filesQueryRepo, controller.filesCmdRepo,
		controller.activityRecordCmdRepo, createDto,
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
			tkPresentation.LiaisonResponseStatusCreated, successResponse,
		),
	)
}

func (controller *FilesController) parseSourcePaths(
	rawSourcePathsUnknownType any,
) ([]tkValueObject.UnixAbsoluteFilePath, error) {
	sourcePaths := []tkValueObject.UnixAbsoluteFilePath{}

	rawSourcePathsStrSlice := []string{}
	switch rawSourcePathsValues := rawSourcePathsUnknownType.(type) {
	case string:
		rawSourcePathsStrSlice = []string{rawSourcePathsValues}
	case []string:
		rawSourcePathsStrSlice = rawSourcePathsValues
	case []any:
		for _, rawSourcePath := range rawSourcePathsValues {
			rawSourcePathStr, err := tkVoUtil.InterfaceToString(rawSourcePath)
			if err != nil {
				slog.Debug(err.Error(), slog.Any("rawSourcePath", rawSourcePath))
				continue
			}
			rawSourcePathsStrSlice = append(rawSourcePathsStrSlice, rawSourcePathStr)
		}
	default:
		return sourcePaths, errors.New("SourcePathsMustBeStringSlice")
	}

	for _, rawSourcePath := range rawSourcePathsStrSlice {
		sourcePath, err := tkValueObject.NewUnixAbsoluteFilePath(rawSourcePath, false)
		if err != nil {
			slog.Debug(err.Error(), slog.String("rawSourcePath", rawSourcePath))
			continue
		}

		sourcePaths = append(sourcePaths, sourcePath)
	}

	return sourcePaths, nil
}

func (controller *FilesController) Update(echoContext echo.Context) error {
	requiredParams := []string{"sourcePaths"}
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if requestData["sourcePaths"] == nil {
		if _, exists := requestData["sourcePath"]; exists {
			requestData["sourcePaths"] = requestData["sourcePath"]
		}
	}

	err := tkPresentation.RequiredParamsInspector(
		requestData, requiredParams,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	sourcePaths, err := controller.parseSourcePaths(requestData["sourcePaths"])
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	var destinationPathPtr *tkValueObject.UnixAbsoluteFilePath
	if requestData["destinationPath"] != nil {
		destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(
			requestData["destinationPath"], false,
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
		destinationPathPtr = &destinationPath
	}

	var permissionsPtr *valueObject.UnixFilePermissions
	if requestData["permissions"] != nil {
		permissions, err := valueObject.NewUnixFilePermissions(
			requestData["permissions"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
		permissionsPtr = &permissions
	}

	var encodedContentPtr *valueObject.EncodedContent
	if requestData["encodedContent"] != nil {
		encodedContent, err := valueObject.NewEncodedContent(
			requestData["encodedContent"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
		encodedContentPtr = &encodedContent
	}

	var ownershipPtr *tkValueObject.UnixFileOwnership
	if requestData["ownership"] != nil {
		ownership, err := tkValueObject.NewUnixFileOwnership(
			requestData["ownership"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
		ownershipPtr = &ownership
	}

	var shouldFixPermissionsPtr *bool
	if requestData["shouldFixPermissions"] != nil {
		shouldFixPermissions, err := tkVoUtil.InterfaceToBool(
			requestData["shouldFixPermissions"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
		shouldFixPermissionsPtr = &shouldFixPermissions
	}

	rawAccountId := requestData["operatorAccountId"]
	if rawAccountId == nil {
		rawAccountId = echoContext.Get("operatorAccountId")
	}
	operatorAccountId, err := tkValueObject.NewAccountId(rawAccountId)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	operatorIpAddress, err := tkValueObject.NewIpAddress(
		requestData["operatorIpAddress"],
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	updateUnixFileDto := dto.NewUpdateUnixFiles(
		sourcePaths, destinationPathPtr, permissionsPtr, encodedContentPtr,
		ownershipPtr, shouldFixPermissionsPtr, operatorAccountId, operatorIpAddress,
	)

	updateUnixFileUc := useCase.NewUpdateUnixFiles(
		controller.filesQueryRepo, controller.filesCmdRepo, controller.activityRecordCmdRepo,
	)
	updateProcessInfo, err := updateUnixFileUc.Execute(updateUnixFileDto)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusInfraError, err.Error(),
			),
		)
	}

	hasSuccess := len(updateProcessInfo.FilePathsSuccessfullyUpdated) > 0
	hasFailures := len(updateProcessInfo.FailedPathsWithReason) > 0
	if !hasSuccess && hasFailures {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusInfraError, updateProcessInfo,
			),
		)
	}
	wasPartiallySuccessful := hasSuccess && hasFailures
	if wasPartiallySuccessful {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusMultiStatus, updateProcessInfo,
			),
		)
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext,
		sharedHelper.NewLiaisonResponseNoMessage(
			tkPresentation.LiaisonResponseStatusSuccess, updateProcessInfo,
		),
	)
}

func (controller *FilesController) Copy(echoContext echo.Context) error {
	requiredParams := []string{"sourcePath", "destinationPath"}
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}
	err := tkPresentation.RequiredParamsInspector(
		requestData, requiredParams,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	sourcePath, err := tkValueObject.NewUnixAbsoluteFilePath(requestData["sourcePath"], false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(requestData["destinationPath"], false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	shouldOverwrite := false
	if requestData["shouldOverwrite"] != nil {
		var err error
		shouldOverwrite, err = tkVoUtil.InterfaceToBool(requestData["shouldOverwrite"])
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError,
					"InvalidShouldOverwrite",
				),
			)
		}
	}

	rawAccountId := requestData["operatorAccountId"]
	if rawAccountId == nil {
		rawAccountId = echoContext.Get("operatorAccountId")
	}
	operatorAccountId, err := tkValueObject.NewAccountId(rawAccountId)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	operatorIpAddress, err := tkValueObject.NewIpAddress(
		requestData["operatorIpAddress"],
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	copyDto := dto.NewCopyUnixFile(
		sourcePath, destinationPath, shouldOverwrite, operatorAccountId,
		operatorIpAddress,
	)

	err = useCase.CopyUnixFile(
		controller.filesQueryRepo, controller.filesCmdRepo,
		controller.activityRecordCmdRepo, copyDto,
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
			tkPresentation.LiaisonResponseStatusCreated, "FileCopied",
		),
	)
}

func (controller *FilesController) Delete(echoContext echo.Context) error {
	requiredParams := []string{"sourcePaths"}
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if requestData["sourcePaths"] == nil {
		if _, exists := requestData["sourcePath"]; exists {
			requestData["sourcePaths"] = requestData["sourcePath"]
		}
	}

	err := tkPresentation.RequiredParamsInspector(
		requestData, requiredParams,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	sourcePaths, err := controller.parseSourcePaths(requestData["sourcePaths"])
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	hardDelete := false
	if requestData["hardDelete"] != nil {
		var err error
		hardDelete, err = tkVoUtil.InterfaceToBool(requestData["hardDelete"])
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, "InvalidHardDelete",
				),
			)
		}
	}

	rawAccountId := requestData["operatorAccountId"]
	if rawAccountId == nil {
		rawAccountId = echoContext.Get("operatorAccountId")
	}
	operatorAccountId, err := tkValueObject.NewAccountId(rawAccountId)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	operatorIpAddress, err := tkValueObject.NewIpAddress(
		requestData["operatorIpAddress"],
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	deleteDto := dto.NewDeleteUnixFiles(
		sourcePaths, hardDelete, operatorAccountId, operatorIpAddress,
	)

	deleteUnixFiles := useCase.NewDeleteUnixFiles(
		controller.filesQueryRepo, controller.filesCmdRepo,
		controller.activityRecordCmdRepo,
	)

	err = deleteUnixFiles.Execute(deleteDto)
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
			tkPresentation.LiaisonResponseStatusSuccess, "FilesDeleted",
		),
	)
}

func (controller *FilesController) Compress(echoContext echo.Context) error {
	requiredParams := []string{"sourcePaths", "destinationPath"}
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if requestData["sourcePaths"] == nil {
		if _, exists := requestData["sourcePath"]; exists {
			requestData["sourcePaths"] = requestData["sourcePath"]
		}
	}

	err := tkPresentation.RequiredParamsInspector(
		requestData, requiredParams,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	sourcePaths, err := controller.parseSourcePaths(requestData["sourcePaths"])
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(requestData["destinationPath"], false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	var compressionUnixTypePtr *valueObject.UnixCompressionType
	if requestData["compressionType"] != nil {
		compressionUnixType, err := valueObject.NewUnixCompressionType(
			requestData["compressionType"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
		compressionUnixTypePtr = &compressionUnixType
	}

	rawAccountId := requestData["operatorAccountId"]
	if rawAccountId == nil {
		rawAccountId = echoContext.Get("operatorAccountId")
	}
	operatorAccountId, err := tkValueObject.NewAccountId(rawAccountId)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	operatorIpAddress, err := tkValueObject.NewIpAddress(
		requestData["operatorIpAddress"],
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	compressDto := dto.NewCompressUnixFiles(
		sourcePaths, destinationPath, compressionUnixTypePtr, operatorAccountId,
		operatorIpAddress,
	)

	compressionProcessInfo, err := useCase.CompressUnixFiles(
		controller.filesQueryRepo, controller.filesCmdRepo,
		controller.activityRecordCmdRepo, compressDto,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusInfraError, err.Error(),
			),
		)
	}

	liaisonStatus := tkPresentation.LiaisonResponseStatusCreated

	hasSuccess := len(compressionProcessInfo.FilePathsSuccessfullyCompressed) > 0
	hasFailures := len(compressionProcessInfo.FailedPathsWithReason) > 0
	wasPartiallySuccessful := hasSuccess && hasFailures
	if wasPartiallySuccessful {
		liaisonStatus = tkPresentation.LiaisonResponseStatusMultiStatus
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext,
		sharedHelper.NewLiaisonResponseNoMessage(liaisonStatus, compressionProcessInfo),
	)
}

func (controller *FilesController) Extract(echoContext echo.Context) error {
	requiredParams := []string{"sourcePath", "destinationPath"}
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}
	err := tkPresentation.RequiredParamsInspector(
		requestData, requiredParams,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	sourcePath, err := tkValueObject.NewUnixAbsoluteFilePath(requestData["sourcePath"], false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(requestData["destinationPath"], false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	rawAccountId := requestData["operatorAccountId"]
	if rawAccountId == nil {
		rawAccountId = echoContext.Get("operatorAccountId")
	}
	operatorAccountId, err := tkValueObject.NewAccountId(rawAccountId)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	operatorIpAddress, err := tkValueObject.NewIpAddress(
		requestData["operatorIpAddress"],
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	extractDto := dto.NewExtractUnixFiles(
		sourcePath, destinationPath, operatorAccountId, operatorIpAddress,
	)

	err = useCase.ExtractUnixFiles(
		controller.filesQueryRepo, controller.filesCmdRepo,
		controller.activityRecordCmdRepo, extractDto,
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
			tkPresentation.LiaisonResponseStatusCreated, "FilesExtracted",
		),
	)
}

func (controller *FilesController) Upload(echoContext echo.Context) error {
	requiredParams := []string{"destinationPath", "files"}
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	err := tkPresentation.RequiredParamsInspector(
		requestData, requiredParams,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(requestData["destinationPath"], false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	filesByField, isFilesMap := requestData["files"].(map[string][]*multipart.FileHeader)
	if !isFilesMap {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, "InvalidFilesStructure",
			),
		)
	}

	var filesToUpload []valueObject.FileStreamHandler
	for _, fieldFiles := range filesByField {
		for _, requestDataFile := range fieldFiles {
			fileStreamHandler, err := valueObject.NewFileStreamHandler(requestDataFile)
			if err != nil {
				return tkPresentation.LiaisonApiResponseEmitter(
					echoContext,
					sharedHelper.NewLiaisonResponseNoMessage(
						tkPresentation.LiaisonResponseStatusUserError, err.Error(),
					),
				)
			}
			filesToUpload = append(filesToUpload, fileStreamHandler)
		}
	}

	rawAccountId := requestData["operatorAccountId"]
	if rawAccountId == nil {
		rawAccountId = echoContext.Get("operatorAccountId")
	}
	operatorAccountId, err := tkValueObject.NewAccountId(rawAccountId)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	operatorIpAddress, err := tkValueObject.NewIpAddress(
		requestData["operatorIpAddress"],
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	uploadDto := dto.NewUploadUnixFiles(
		destinationPath, filesToUpload, operatorAccountId, operatorIpAddress,
	)

	uploadProcessInfo, err := useCase.UploadUnixFiles(
		controller.filesQueryRepo, controller.filesCmdRepo,
		controller.activityRecordCmdRepo, uploadDto,
	)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusInfraError, err.Error(),
			),
		)
	}

	hasSuccess := len(uploadProcessInfo.FileNamesSuccessfullyUploaded) > 0
	hasFailures := len(uploadProcessInfo.FailedNamesWithReason) > 0
	if !hasSuccess && hasFailures {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusInfraError, uploadProcessInfo,
			),
		)
	}
	wasPartiallySuccessful := hasSuccess && hasFailures
	if wasPartiallySuccessful {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusMultiStatus, uploadProcessInfo,
			),
		)
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext,
		sharedHelper.NewLiaisonResponseNoMessage(
			tkPresentation.LiaisonResponseStatusSuccess, uploadProcessInfo,
		),
	)
}

func (controller *FilesController) Download(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	sourcePath, err := tkValueObject.NewUnixAbsoluteFilePath(requestData["sourcePath"], false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	sourceFileName, err := sourcePath.ReadFileName(false)
	if err != nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError, err.Error(),
			),
		)
	}

	return echoContext.Attachment(sourcePath.String(), sourceFileName.String())
}
