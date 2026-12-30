package servicesInfra

import (
	"testing"

	testHelpers "github.com/goinfinite/os/src/devUtils"
	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/valueObject"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
)

func TestProcessManagerProcessIsMissing(testHandle *testing.T) {
	testCases := []struct {
		name           string
		output         string
		expectedResult bool
	}{
		{
			name: "MissingProcessError",
			output: "backend: ERROR (no such process) " +
				"{\"stdErr\":\"\",\"exitCode\":1}",
			expectedResult: true,
		},
		{
			name:           "UnrelatedProcessManagerError",
			output:         "ERROR (spawn error)",
			expectedResult: false,
		},
	}

	for _, testCase := range testCases {
		testHandle.Run(testCase.name, func(subtest *testing.T) {
			actualResult := (&ServicesCmdRepo{}).processManagerProcessIsMissing(
				testCase.output,
			)
			if actualResult != testCase.expectedResult {
				subtest.Errorf(
					"UnexpectedResult: expected %t, got %t for %q",
					testCase.expectedResult, actualResult, testCase.output,
				)
			}
		})
	}
}

func TestServiceCmdRepo(t *testing.T) {
	testHelpers.LoadEnvVars()
	persistentDbSvc, _ := internalDbInfra.NewPersistentDatabaseService()
	servicesCmdRepo := NewServicesCmdRepo(persistentDbSvc)

	t.Run("CreateCustomService", func(t *testing.T) {
		t.Skip("SkipCreateCustomServiceTest")

		portBinding, err := valueObject.NewPortBinding(
			"8000/http",
		)
		if err != nil {
			t.Errorf("NewPortBindingFailed : %v", err)
			return
		}

		serviceName, _ := valueObject.NewServiceName("python-ws")
		serviceType, _ := valueObject.NewServiceType("webserver")
		unixCommand, _ := tkValueObject.NewUnixCommand("python3 -m http.server")
		err = servicesCmdRepo.CreateCustom(dto.CreateCustomService{
			Name:              serviceName,
			Type:              serviceType,
			StartCmd:          unixCommand,
			PortBindings:      []valueObject.PortBinding{portBinding},
			OperatorAccountId: tkValueObject.AccountIdSystem,
			OperatorIpAddress: tkValueObject.IpAddressLocal,
		})
		if err != nil {
			t.Errorf("CreateCustomServiceFailed : %v", err)
			return
		}
	})
}
