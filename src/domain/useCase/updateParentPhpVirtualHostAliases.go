package useCase

import (
	"errors"
	"log/slog"

	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/repository"
	"github.com/goinfinite/os/src/domain/valueObject"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
)

func updateParentPhpVirtualHostAliases(
	vhostQueryRepo repository.VirtualHostQueryRepo,
	runtimeCmdRepo repository.RuntimeCmdRepo,
	servicesQueryRepo repository.ServicesQueryRepo,
	parentHostname tkValueObject.Fqdn,
) error {
	isPhpWebServerInstalled, err := servicesQueryRepo.IsInstalled(
		valueObject.ServiceNamePhpWebServer,
	)
	if err != nil {
		slog.Error(
			"ReadPhpWebServerInstallationError",
			slog.String("err", err.Error()),
		)
		return errors.New("ReadPhpWebServerInstallationError")
	}
	if !isPhpWebServerInstalled {
		return nil
	}

	parentVirtualHostEntity, err := vhostQueryRepo.ReadFirst(
		dto.ReadVirtualHostsRequest{
			Hostname: &parentHostname,
		},
	)
	if err != nil {
		slog.Error(
			"ReadAliasParentVirtualHostError",
			slog.String("err", err.Error()),
		)
		return errors.New("ReadAliasParentVirtualHostError")
	}

	err = runtimeCmdRepo.UpdatePhpVirtualHostAliases(
		parentVirtualHostEntity.Hostname,
		parentVirtualHostEntity.AliasesHostnames,
	)
	if err != nil {
		slog.Error(
			"UpdatePhpVirtualHostAliasesError",
			slog.String("err", err.Error()),
		)
		return errors.New("UpdatePhpVirtualHostAliasesError")
	}

	return nil
}
