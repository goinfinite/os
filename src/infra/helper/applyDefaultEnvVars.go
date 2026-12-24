package infraHelper

import (
	"errors"
	"os"

	infraEnvs "github.com/goinfinite/os/src/infra/envs"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
)

func ApplyDefaultEnvVars() error {
	defaultEnvValues := []struct {
		envKey   string
		envValue string
	}{
		{
			envKey:   infraEnvs.IpExtractHeaderEnvKey,
			envValue: infraEnvs.IpExtractHeaderDefaultValue,
		},
		{
			envKey:   tkInfraDb.TrailDatabaseFilePathEnvVarName,
			envValue: infraEnvs.TrailDatabaseFilePath,
		},
	}

	for _, defaultEnv := range defaultEnvValues {
		if os.Getenv(defaultEnv.envKey) != "" {
			continue
		}

		setEnvErr := os.Setenv(defaultEnv.envKey, defaultEnv.envValue)
		if setEnvErr != nil {
			return errors.New(
				"ApplyDefaultEnvVarsError (" + defaultEnv.envKey + "): " +
					setEnvErr.Error(),
			)
		}
	}

	return nil
}
