package testHelpers

import (
	"log/slog"
	"os"

	infraEnvs "github.com/goinfinite/os/src/infra/envs"
	infraHelper "github.com/goinfinite/os/src/infra/helper"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
)

func LoadEnvVars() {
	envFilePath, err := tkValueObject.NewUnixAbsoluteFilePath(
		infraEnvs.InfiniteOsEnvFilePath, false,
	)
	if err != nil {
		slog.Error("InvalidEnvFilePath", slog.String("err", err.Error()))
		os.Exit(1)
	}

	requiredEnvVars := []string{
		"ACCOUNT_API_KEY_SECRET",
		"JWT_SECRET",
	}
	autoFillableEnvVars := []string{
		"ACCOUNT_API_KEY_SECRET",
		"JWT_SECRET",
	}

	envsInspector := tkPresentation.NewEnvsInspector(
		&envFilePath, requiredEnvVars, autoFillableEnvVars,
	)
	inspectErr := envsInspector.Inspect()
	if inspectErr != nil {
		slog.Error("EnvsInspectorError", slog.String("err", inspectErr.Error()))
		os.Exit(1)
	}

	defaultEnvErr := infraHelper.ApplyDefaultEnvVars()
	if defaultEnvErr != nil {
		slog.Error(
			"ApplyDefaultEnvVarsError",
			slog.String("err", defaultEnvErr.Error()),
		)
		os.Exit(1)
	}
}

func ReadPersistentDbSvc() *internalDbInfra.PersistentDatabaseService {
	persistentDbSvc, err := internalDbInfra.NewPersistentDatabaseService()
	if err != nil {
		panic("ReadPersistentDbSvcError: " + err.Error())
	}
	return persistentDbSvc
}
