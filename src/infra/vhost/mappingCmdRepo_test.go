package vhostInfra

import (
	"os"
	"strings"
	"testing"

	testHelpers "github.com/goinfinite/os/src/devUtils"
	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/valueObject"
	infraEnvs "github.com/goinfinite/os/src/infra/envs"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	tkDto "github.com/goinfinite/tk/src/domain/dto"
)

func TestCreateMappingSecurityRuleRollsBackAfterValidationFailure(
	testHandle *testing.T,
) {
	testHelpers.LoadEnvVars()

	persistentDbSvc, _ := internalDbInfra.NewPersistentDatabaseService()
	mappingCmdRepo := NewMappingCmdRepo(persistentDbSvc)
	mappingQueryRepo := NewMappingQueryRepo(persistentDbSvc)

	ruleName, err := valueObject.NewMappingSecurityRuleName(
		"rollback-validation-test",
	)
	if err != nil {
		testHandle.Fatalf("MappingSecurityRuleNameCreationFailed: %v", err)
	}

	invalidSoftLimit := uint(0)
	createDto := dto.CreateMappingSecurityRule{
		Name:              ruleName,
		RpsSoftLimitPerIp: &invalidSoftLimit,
	}

	existingFiles, err := os.ReadDir(infraEnvs.MappingsSecurityRulesConfDir)
	if err != nil && !os.IsNotExist(err) {
		testHandle.Fatalf("ReadSecurityRulesDirFailed: %v", err)
	}

	ruleId, err := mappingCmdRepo.CreateSecurityRule(createDto)
	if err == nil {
		testHandle.Fatal("ExpectedWebServerConfigValidationError")
	}
	if !strings.Contains(err.Error(), "WebServerConfigValidationError") {
		testHandle.Fatalf("ExpectedValidationError, got: %v", err)
	}
	if ruleId != 0 {
		testHandle.Errorf("ExpectedZeroRuleIdAfterRollback, got %d", ruleId)
	}

	readResponse, readErr := mappingQueryRepo.ReadSecurityRule(
		dto.ReadMappingSecurityRulesRequest{
			Pagination: tkDto.PaginationUnpaginated,
		},
	)
	if readErr != nil {
		testHandle.Fatalf("ReadMappingSecurityRulesFailed: %v", readErr)
	}
	for _, ruleEntity := range readResponse.MappingSecurityRules {
		if ruleEntity.Name == ruleName {
			testHandle.Errorf("ExpectedRolledBackSecurityRuleAbsent")
		}
	}

	currentFiles, readErr := os.ReadDir(infraEnvs.MappingsSecurityRulesConfDir)
	if readErr != nil && !os.IsNotExist(readErr) {
		testHandle.Fatalf("ReadSecurityRulesDirFailed: %v", readErr)
	}
	if len(currentFiles) != len(existingFiles) {
		testHandle.Errorf(
			"ExpectedNoSecurityRuleFilesAfterRollback, before: %d, after: %d",
			len(existingFiles), len(currentFiles),
		)
	}
}
