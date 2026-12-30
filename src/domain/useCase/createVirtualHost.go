package useCase

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/repository"
	"github.com/goinfinite/os/src/domain/valueObject"
	tkRepository "github.com/goinfinite/tk/src/domain/repository"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
)

func CreateVirtualHost(
	vhostQueryRepo repository.VirtualHostQueryRepo,
	vhostCmdRepo repository.VirtualHostCmdRepo,
	runtimeCmdRepo repository.RuntimeCmdRepo,
	servicesQueryRepo repository.ServicesQueryRepo,
	activityRecordCmdRepo tkRepository.ActivityRecordCmdRepo,
	createDto dto.CreateVirtualHost,
) error {
	_, err := vhostQueryRepo.ReadFirst(dto.ReadVirtualHostsRequest{
		Hostname: &createDto.Hostname,
	})
	if err == nil {
		return errors.New("HostnameAlreadyInUse")
	}

	if createDto.Type == valueObject.VirtualHostTypeAlias &&
		createDto.ParentHostname == nil {
		return errors.New("AliasMissingParentHostname")
	}

	isWildcardHostname := strings.HasPrefix(createDto.Hostname.String(), "*.")
	if isWildcardHostname {
		hostnameWithoutWildcardStr := strings.Replace(createDto.Hostname.String(), "*.", "", 1)
		hostnameWithoutWildcard, err := tkValueObject.NewFqdn(hostnameWithoutWildcardStr)
		if err != nil {
			return errors.New("RemoveWildcardFromHostnameError")
		}

		createDto.Type = valueObject.VirtualHostTypeWildcard
		createDto.Hostname = hostnameWithoutWildcard
	}

	if createDto.Type == valueObject.VirtualHostTypeAlias {
		parentVirtualHostEntity, err := vhostQueryRepo.ReadFirst(dto.ReadVirtualHostsRequest{
			Hostname: createDto.ParentHostname,
		})
		if err != nil {
			slog.Error("ReadAliasParentVirtualHostError", slog.String("err", err.Error()))
			return errors.New("ReadAliasParentVirtualHostError")
		}

		if parentVirtualHostEntity.Type == valueObject.VirtualHostTypeAlias {
			return errors.New("AliasParentVirtualHostCannotAlsoBeAlias")
		}
	}

	if createDto.Type == valueObject.VirtualHostTypeWildcard {
		isWildcard := true
		createDto.IsWildcard = &isWildcard
	}

	err = vhostCmdRepo.Create(createDto)
	if err != nil {
		slog.Error("CreateVirtualHostError", slog.String("err", err.Error()))
		return errors.New("CreateVirtualHostInfraError")
	}

	if createDto.Type == valueObject.VirtualHostTypeAlias {
		err = updateParentPhpVirtualHostAliases(
			vhostQueryRepo, runtimeCmdRepo, servicesQueryRepo,
			*createDto.ParentHostname,
		)
		if err != nil {
			return err
		}
	}

	NewCreateSecurityActivityRecord(activityRecordCmdRepo).
		CreateVirtualHost(createDto)

	return nil
}
