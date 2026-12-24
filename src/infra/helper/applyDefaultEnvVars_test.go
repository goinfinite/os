package infraHelper

import (
	"os"
	"testing"

	infraEnvs "github.com/goinfinite/os/src/infra/envs"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
)

func TestApplyDefaultEnvVars(t *testing.T) {
	testCases := []struct {
		name          string
		envKey        string
		initialValue  string
		expectedValue string
	}{
		{
			name:          "EmptyIpExtractHeaderUsesDefault",
			envKey:        infraEnvs.IpExtractHeaderEnvKey,
			initialValue:  "",
			expectedValue: infraEnvs.IpExtractHeaderDefaultValue,
		},
		{
			name:          "CustomIpExtractHeaderIsPreserved",
			envKey:        infraEnvs.IpExtractHeaderEnvKey,
			initialValue:  "X-Custom-Client-Ip",
			expectedValue: "X-Custom-Client-Ip",
		},
		{
			name:          "EmptyTrailDatabaseFilePathUsesDefault",
			envKey:        tkInfraDb.TrailDatabaseFilePathEnvVarName,
			initialValue:  "",
			expectedValue: infraEnvs.TrailDatabaseFilePath,
		},
		{
			name:          "CustomTrailDatabaseFilePathIsPreserved",
			envKey:        tkInfraDb.TrailDatabaseFilePathEnvVarName,
			initialValue:  "/tmp/custom-trail.db",
			expectedValue: "/tmp/custom-trail.db",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv(
				infraEnvs.IpExtractHeaderEnvKey,
				infraEnvs.IpExtractHeaderDefaultValue,
			)
			t.Setenv(
				tkInfraDb.TrailDatabaseFilePathEnvVarName,
				infraEnvs.TrailDatabaseFilePath,
			)
			t.Setenv(testCase.envKey, testCase.initialValue)

			err := ApplyDefaultEnvVars()
			if err != nil {
				t.Fatalf("ApplyDefaultEnvVarsFailed: %v", err)
			}

			actualValue := os.Getenv(testCase.envKey)
			if actualValue != testCase.expectedValue {
				t.Errorf(
					"UnexpectedEnvValue: expected '%s', got '%s'",
					testCase.expectedValue, actualValue,
				)
			}
		})
	}
}
