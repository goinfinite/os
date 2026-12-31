package useCase

import (
	"errors"
	"testing"

	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/entity"
	"github.com/goinfinite/os/src/domain/repository"
	tkDto "github.com/goinfinite/tk/src/domain/dto"
	tkRepository "github.com/goinfinite/tk/src/domain/repository"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
)

type batchMoveFilesQueryRepo struct {
	repository.FilesQueryRepo
	destinationPath tkValueObject.UnixAbsoluteFilePath
	destinationFile entity.UnixFile
}

func (repo *batchMoveFilesQueryRepo) ReadFirst(
	unixFilePath tkValueObject.UnixAbsoluteFilePath,
) (entity.UnixFile, error) {
	if unixFilePath != repo.destinationPath {
		return entity.UnixFile{}, errors.New("FileNotFound")
	}

	return repo.destinationFile, nil
}

type batchMoveFilesCmdRepo struct {
	repository.FilesCmdRepo
	moveDtos []dto.MoveUnixFile
}

func (repo *batchMoveFilesCmdRepo) Move(moveDto dto.MoveUnixFile) error {
	repo.moveDtos = append(repo.moveDtos, moveDto)
	return nil
}

func (repo *batchMoveFilesCmdRepo) UpdateOwnership(
	dto.UpdateUnixFileOwnership,
) error {
	return nil
}

type batchMoveActivityRecordRepo struct {
	tkRepository.ActivityRecordCmdRepo
}

func (repo batchMoveActivityRecordRepo) Create(
	tkDto.CreateActivityRecord,
) error {
	return nil
}

func TestUpdateUnixFilesMovesMultipleSourcesIntoDestinationDirectory(
	test *testing.T,
) {
	sourcePathA, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/source/a.txt", false,
	)
	if err != nil {
		test.Fatalf("SourcePathACreationFailed: %v", err)
	}
	sourcePathB, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/source/b.txt", false,
	)
	if err != nil {
		test.Fatalf("SourcePathBCreationFailed: %v", err)
	}
	destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/destination", false,
	)
	if err != nil {
		test.Fatalf("DestinationPathCreationFailed: %v", err)
	}

	queryRepo := &batchMoveFilesQueryRepo{
		destinationPath: destinationPath,
		destinationFile: entity.UnixFile{
			MimeType: tkValueObject.MimeTypeDirectory,
		},
	}
	cmdRepo := &batchMoveFilesCmdRepo{}
	updateUnixFiles := NewUpdateUnixFiles(
		queryRepo, cmdRepo, batchMoveActivityRecordRepo{},
	)
	updateDto := dto.NewUpdateUnixFiles(
		[]tkValueObject.UnixAbsoluteFilePath{sourcePathA, sourcePathB},
		&destinationPath, nil, nil, nil, nil,
		tkValueObject.AccountIdSystem, tkValueObject.IpAddressLocal,
	)

	report, err := updateUnixFiles.Execute(updateDto)
	if err != nil {
		test.Fatalf("UpdateUnixFilesFailed: %v", err)
	}
	if len(cmdRepo.moveDtos) != 2 {
		test.Fatalf("ExpectedTwoMoveCalls, got %d", len(cmdRepo.moveDtos))
	}

	expectedDestinationPaths := []string{
		"/app/destination/a.txt",
		"/app/destination/b.txt",
	}
	for index, moveDto := range cmdRepo.moveDtos {
		if moveDto.DestinationPath.String() != expectedDestinationPaths[index] {
			test.Errorf(
				"DestinationPathMismatch: expected %s, got %s",
				expectedDestinationPaths[index], moveDto.DestinationPath.String(),
			)
		}
	}
	if len(report.FilePathsSuccessfullyUpdated) != 2 {
		test.Errorf(
			"ExpectedTwoSuccessfulUpdates, got %d",
			len(report.FilePathsSuccessfullyUpdated),
		)
	}
	if len(report.FailedPathsWithReason) != 0 {
		test.Errorf(
			"ExpectedNoFailures, got %d", len(report.FailedPathsWithReason),
		)
	}
}

func TestUpdateUnixFilesRejectsBatchMoveToNonDirectory(test *testing.T) {
	sourcePathA, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/source/a.txt", false,
	)
	if err != nil {
		test.Fatalf("SourcePathACreationFailed: %v", err)
	}
	sourcePathB, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/source/b.txt", false,
	)
	if err != nil {
		test.Fatalf("SourcePathBCreationFailed: %v", err)
	}
	destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/destination", false,
	)
	if err != nil {
		test.Fatalf("DestinationPathCreationFailed: %v", err)
	}

	queryRepo := &batchMoveFilesQueryRepo{
		destinationPath: destinationPath,
		destinationFile: entity.UnixFile{
			MimeType: tkValueObject.MimeTypeGeneric,
		},
	}
	cmdRepo := &batchMoveFilesCmdRepo{}
	updateUnixFiles := NewUpdateUnixFiles(
		queryRepo, cmdRepo, batchMoveActivityRecordRepo{},
	)
	updateDto := dto.NewUpdateUnixFiles(
		[]tkValueObject.UnixAbsoluteFilePath{sourcePathA, sourcePathB},
		&destinationPath, nil, nil, nil, nil,
		tkValueObject.AccountIdSystem, tkValueObject.IpAddressLocal,
	)

	report, err := updateUnixFiles.Execute(updateDto)
	if err == nil || err.Error() != "DestinationPathIsNotDir" {
		test.Fatalf("ExpectedDestinationPathIsNotDir, got %v", err)
	}
	if len(cmdRepo.moveDtos) != 0 {
		test.Errorf("ExpectedNoMoveCalls, got %d", len(cmdRepo.moveDtos))
	}
	if len(report.FilePathsSuccessfullyUpdated) != 0 {
		test.Errorf(
			"ExpectedNoSuccessfulUpdates, got %d",
			len(report.FilePathsSuccessfullyUpdated),
		)
	}
}

func TestUpdateUnixFilesRejectsBatchMoveToMissingDirectory(test *testing.T) {
	sourcePathA, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/source/a.txt", false,
	)
	if err != nil {
		test.Fatalf("SourcePathACreationFailed: %v", err)
	}
	sourcePathB, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/source/b.txt", false,
	)
	if err != nil {
		test.Fatalf("SourcePathBCreationFailed: %v", err)
	}
	destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/missing-destination", false,
	)
	if err != nil {
		test.Fatalf("DestinationPathCreationFailed: %v", err)
	}

	queryRepo := &batchMoveFilesQueryRepo{}
	cmdRepo := &batchMoveFilesCmdRepo{}
	updateUnixFiles := NewUpdateUnixFiles(
		queryRepo, cmdRepo, batchMoveActivityRecordRepo{},
	)
	updateDto := dto.NewUpdateUnixFiles(
		[]tkValueObject.UnixAbsoluteFilePath{sourcePathA, sourcePathB},
		&destinationPath, nil, nil, nil, nil,
		tkValueObject.AccountIdSystem, tkValueObject.IpAddressLocal,
	)

	report, err := updateUnixFiles.Execute(updateDto)
	if err == nil || err.Error() != "DestinationDirectoryNotFound" {
		test.Fatalf("ExpectedDestinationDirectoryNotFound, got %v", err)
	}
	if len(cmdRepo.moveDtos) != 0 {
		test.Errorf("ExpectedNoMoveCalls, got %d", len(cmdRepo.moveDtos))
	}
	if len(report.FilePathsSuccessfullyUpdated) != 0 {
		test.Errorf(
			"ExpectedNoSuccessfulUpdates, got %d",
			len(report.FilePathsSuccessfullyUpdated),
		)
	}
}

func TestUpdateUnixFilesPreservesSingleSourceDestinationPath(test *testing.T) {
	sourcePath, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/source/a.txt", false,
	)
	if err != nil {
		test.Fatalf("SourcePathCreationFailed: %v", err)
	}
	destinationPath, err := tkValueObject.NewUnixAbsoluteFilePath(
		"/app/destination/renamed.txt", false,
	)
	if err != nil {
		test.Fatalf("DestinationPathCreationFailed: %v", err)
	}

	queryRepo := &batchMoveFilesQueryRepo{}
	cmdRepo := &batchMoveFilesCmdRepo{}
	updateUnixFiles := NewUpdateUnixFiles(
		queryRepo, cmdRepo, batchMoveActivityRecordRepo{},
	)
	updateDto := dto.NewUpdateUnixFiles(
		[]tkValueObject.UnixAbsoluteFilePath{sourcePath},
		&destinationPath, nil, nil, nil, nil,
		tkValueObject.AccountIdSystem, tkValueObject.IpAddressLocal,
	)

	report, err := updateUnixFiles.Execute(updateDto)
	if err != nil {
		test.Fatalf("UpdateUnixFilesFailed: %v", err)
	}
	if len(cmdRepo.moveDtos) != 1 {
		test.Fatalf("ExpectedOneMoveCall, got %d", len(cmdRepo.moveDtos))
	}
	if cmdRepo.moveDtos[0].DestinationPath != destinationPath {
		test.Errorf(
			"DestinationPathMismatch: expected %s, got %s",
			destinationPath.String(), cmdRepo.moveDtos[0].DestinationPath.String(),
		)
	}
	if len(report.FilePathsSuccessfullyUpdated) != 1 {
		test.Errorf(
			"ExpectedOneSuccessfulUpdate, got %d",
			len(report.FilePathsSuccessfullyUpdated),
		)
	}
}
