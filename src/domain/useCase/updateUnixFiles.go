package useCase

import (
	"errors"
	"log/slog"

	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/repository"
	"github.com/goinfinite/os/src/domain/valueObject"
	tkRepository "github.com/goinfinite/tk/src/domain/repository"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
)

type UpdateUnixFiles struct {
	filesQueryRepo        repository.FilesQueryRepo
	filesCmdRepo          repository.FilesCmdRepo
	activityRecordCmdRepo tkRepository.ActivityRecordCmdRepo
}

func NewUpdateUnixFiles(
	filesQueryRepo repository.FilesQueryRepo,
	filesCmdRepo repository.FilesCmdRepo,
	activityRecordCmdRepo tkRepository.ActivityRecordCmdRepo,
) UpdateUnixFiles {
	return UpdateUnixFiles{
		filesQueryRepo:        filesQueryRepo,
		filesCmdRepo:          filesCmdRepo,
		activityRecordCmdRepo: activityRecordCmdRepo,
	}
}

func (uc UpdateUnixFiles) updateFailureFactory(
	filePath tkValueObject.UnixAbsoluteFilePath,
	errMessage string,
) valueObject.UpdateProcessFailure {
	return valueObject.NewUpdateProcessFailure(
		filePath, valueObject.NewFailureReason(errMessage),
	)
}

func (uc UpdateUnixFiles) updateFilePermissions(
	sourcePath tkValueObject.UnixAbsoluteFilePath,
	permissions valueObject.UnixFilePermissions,
) error {
	updatePermissions := dto.NewUpdateUnixFilePermissions(
		sourcePath, permissions, nil,
	)

	err := uc.filesCmdRepo.UpdatePermissions(updatePermissions)
	if err != nil {
		slog.Error("UpdateFilePermissionsError", slog.String("err", err.Error()))
		return errors.New("UpdateFilePermissionsInfraError")
	}

	return nil
}

func (uc UpdateUnixFiles) updateFileContent(
	sourcePath tkValueObject.UnixAbsoluteFilePath,
	encodedContent valueObject.EncodedContent,
) error {
	updateContentDto := dto.NewUpdateUnixFileContent(sourcePath, encodedContent)

	err := uc.filesCmdRepo.UpdateContent(updateContentDto)
	if err != nil {
		slog.Error("UpdateFileContentError", slog.String("err", err.Error()))
		return errors.New("UpdateFileContentInfraError")
	}

	return nil
}

func (uc UpdateUnixFiles) updateFileOwnership(
	sourcePath tkValueObject.UnixAbsoluteFilePath,
	ownership tkValueObject.UnixFileOwnership,
) error {
	updateOwnershipDto := dto.NewUpdateUnixFileOwnership(sourcePath, ownership, false)

	err := uc.filesCmdRepo.UpdateOwnership(updateOwnershipDto)
	if err != nil {
		slog.Error("UpdateFileOwnershipError", slog.String("err", err.Error()))
		return errors.New("UpdateFileOwnershipInfraError")
	}

	return nil
}

func (uc UpdateUnixFiles) fixFilePermissions(
	sourcePath tkValueObject.UnixAbsoluteFilePath,
) error {
	_, err := uc.filesQueryRepo.ReadFirst(sourcePath)
	if err != nil {
		return errors.New("SourcePathNotFound")
	}

	filePermissions := valueObject.NewUnixFileDefaultPermissions()
	dirPermissions := valueObject.NewUnixDirDefaultPermissions()

	sourcePathStr := sourcePath.String()
	if sourcePathStr == "/app/html" {
		dirPermissions, _ = valueObject.NewUnixFilePermissions("777")
	}

	updatePermissionsDto := dto.NewUpdateUnixFilePermissions(
		sourcePath, filePermissions, &dirPermissions,
	)

	err = uc.filesCmdRepo.UpdatePermissions(updatePermissionsDto)
	if err != nil {
		slog.Error("FixFilePermissionsError", slog.String("err", err.Error()))
		return errors.New("FixFilePermissionsInfraError")
	}

	NormalizeKnownUnixFilePathPermissions(uc.filesCmdRepo, sourcePath)

	return nil
}

func (uc UpdateUnixFiles) resolveBatchDestinationPath(
	sourcePath tkValueObject.UnixAbsoluteFilePath,
	destinationDirectoryPath tkValueObject.UnixAbsoluteFilePath,
) (tkValueObject.UnixAbsoluteFilePath, error) {
	sourceFileName, err := sourcePath.ReadFileName(false)
	if err != nil {
		return "", errors.New("ReadSourceFileNameError: " + err.Error())
	}

	destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(
		destinationDirectoryPath.String()+"/"+sourceFileName.String(), false,
	)
	if err != nil {
		return "", errors.New("DefineDestinationPathError: " + err.Error())
	}

	return destinationPath, nil
}

func (uc UpdateUnixFiles) moveFile(
	sourcePath tkValueObject.UnixAbsoluteFilePath,
	destinationPath tkValueObject.UnixAbsoluteFilePath,
) error {
	shouldOverwrite := false
	moveDto := dto.NewMoveUnixFile(sourcePath, destinationPath, shouldOverwrite)

	err := uc.filesCmdRepo.Move(moveDto)
	if err != nil {
		slog.Error("MoveFileError", slog.String("err", err.Error()))
		return errors.New("MoveFileInfraError")
	}

	NormalizeKnownUnixFilePathPermissions(uc.filesCmdRepo, destinationPath)

	return nil
}

func (uc UpdateUnixFiles) Execute(
	updateDto dto.UpdateUnixFiles,
) (dto.UpdateProcessReport, error) {
	updateProcessReport := dto.NewUpdateProcessReport(
		[]tkValueObject.UnixAbsoluteFilePath{},
		[]valueObject.UpdateProcessFailure{},
	)

	shouldMoveIntoDestinationDirectory := len(updateDto.SourcePaths) > 1 &&
		updateDto.DestinationPath != nil
	if shouldMoveIntoDestinationDirectory {
		destinationDirectory, err := uc.filesQueryRepo.ReadFirst(
			*updateDto.DestinationPath,
		)
		if err != nil {
			return updateProcessReport, errors.New("DestinationDirectoryNotFound")
		}
		if !destinationDirectory.MimeType.IsDir() {
			return updateProcessReport, errors.New("DestinationPathIsNotDir")
		}
	}

	for _, sourcePath := range updateDto.SourcePaths {
		if updateDto.Permissions != nil {
			err := uc.updateFilePermissions(sourcePath, *updateDto.Permissions)
			if err != nil {
				updateFailure := uc.updateFailureFactory(sourcePath, err.Error())
				updateProcessReport.FailedPathsWithReason = append(
					updateProcessReport.FailedPathsWithReason, updateFailure,
				)
				continue
			}
		}

		if updateDto.Ownership != nil {
			err := uc.updateFileOwnership(sourcePath, *updateDto.Ownership)
			if err != nil {
				updateFailure := uc.updateFailureFactory(sourcePath, err.Error())
				updateProcessReport.FailedPathsWithReason = append(
					updateProcessReport.FailedPathsWithReason, updateFailure,
				)
				continue
			}
		}

		if updateDto.EncodedContent != nil {
			err := uc.updateFileContent(sourcePath, *updateDto.EncodedContent)
			if err != nil {
				updateFailure := uc.updateFailureFactory(sourcePath, err.Error())
				updateProcessReport.FailedPathsWithReason = append(
					updateProcessReport.FailedPathsWithReason, updateFailure,
				)
				continue
			}
		}

		if updateDto.ShouldFixPermissions != nil {
			err := uc.fixFilePermissions(sourcePath)
			if err != nil {
				updateFailure := uc.updateFailureFactory(sourcePath, err.Error())
				updateProcessReport.FailedPathsWithReason = append(
					updateProcessReport.FailedPathsWithReason, updateFailure,
				)
				continue
			}
		}

		if updateDto.DestinationPath != nil {
			destinationPath := *updateDto.DestinationPath
			if shouldMoveIntoDestinationDirectory {
				resolvedDestinationPath, err := uc.resolveBatchDestinationPath(
					sourcePath, *updateDto.DestinationPath,
				)
				if err != nil {
					updateFailure := uc.updateFailureFactory(sourcePath, err.Error())
					updateProcessReport.FailedPathsWithReason = append(
						updateProcessReport.FailedPathsWithReason, updateFailure,
					)
					continue
				}
				destinationPath = resolvedDestinationPath
			}

			err := uc.moveFile(sourcePath, destinationPath)
			if err != nil {
				updateFailure := uc.updateFailureFactory(sourcePath, err.Error())
				updateProcessReport.FailedPathsWithReason = append(
					updateProcessReport.FailedPathsWithReason, updateFailure,
				)
				continue
			}
		}

		updateProcessReport.FilePathsSuccessfullyUpdated = append(
			updateProcessReport.FilePathsSuccessfullyUpdated, sourcePath,
		)
	}

	NewCreateSecurityActivityRecord(uc.activityRecordCmdRepo).
		UpdateUnixFiles(updateDto)

	return updateProcessReport, nil
}
