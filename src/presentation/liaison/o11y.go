package liaison

import (
	"github.com/goinfinite/os/src/domain/useCase"
	o11yInfra "github.com/goinfinite/os/src/infra/o11y"
	sharedHelper "github.com/goinfinite/os/src/presentation/shared/helper"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
)

type O11yLiaison struct {
	transientDbSvc *tkInfraDb.TransientDatabaseService
}

func NewO11yLiaison(
	transientDbSvc *tkInfraDb.TransientDatabaseService,
) *O11yLiaison {
	return &O11yLiaison{
		transientDbSvc: transientDbSvc,
	}
}

func (liaison *O11yLiaison) ReadOverview() tkPresentation.LiaisonResponse {
	o11yQueryRepo := o11yInfra.NewO11yQueryRepo(liaison.transientDbSvc)

	o11yOverview, err := useCase.ReadO11yOverview(o11yQueryRepo, true)
	if err != nil {
		return sharedHelper.NewLiaisonResponseNoMessage(
			tkPresentation.LiaisonResponseStatusInfraError, err.Error(),
		)
	}

	return sharedHelper.NewLiaisonResponseNoMessage(
		tkPresentation.LiaisonResponseStatusSuccess, o11yOverview,
	)
}
