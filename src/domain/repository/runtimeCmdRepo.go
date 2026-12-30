package repository

import (
	"github.com/goinfinite/os/src/domain/dto"
	"github.com/goinfinite/os/src/domain/entity"
	"github.com/goinfinite/os/src/domain/valueObject"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
)

type RuntimeCmdRepo interface {
	CreatePhpVirtualHost(
		hostname tkValueObject.Fqdn,
		aliasesHostnames []tkValueObject.Fqdn,
	) error
	DeletePhpVirtualHost(hostname tkValueObject.Fqdn) error
	RunPhpCommand(dto.RunPhpCommandRequest) (dto.RunPhpCommandResponse, error)
	UpdatePhpVersion(hostname tkValueObject.Fqdn, version valueObject.PhpVersion) error
	UpdatePhpSettings(
		hostname tkValueObject.Fqdn,
		settings []entity.PhpSetting,
	) error
	UpdatePhpVirtualHostAliases(
		hostname tkValueObject.Fqdn,
		aliasesHostnames []tkValueObject.Fqdn,
	) error
	UpdatePhpModules(
		tkValueObject.Fqdn,
		valueObject.PhpVersion,
		[]entity.PhpModule,
	) (dto.UpdatePhpModulesResponse, error)
}
