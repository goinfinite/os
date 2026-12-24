package apiController

import (
	"errors"
	"time"

	"github.com/goinfinite/os/src/domain/useCase"
	"github.com/goinfinite/os/src/domain/valueObject"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	sslInfra "github.com/goinfinite/os/src/infra/ssl"
	vhostInfra "github.com/goinfinite/os/src/infra/vhost"
	"github.com/goinfinite/os/src/presentation/liaison"
	sharedHelper "github.com/goinfinite/os/src/presentation/shared/helper"
	tkValueObject "github.com/goinfinite/tk/src/domain/valueObject"
	tkInfraDb "github.com/goinfinite/tk/src/infra/db"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type SslController struct {
	persistentDbSvc *internalDbInfra.PersistentDatabaseService
	transientDbSvc  *tkInfraDb.TransientDatabaseService
	sslLiaison      *liaison.SslLiaison
	inputReader     tkPresentation.ApiRequestInputReader
}

func NewSslController(
	persistentDbSvc *internalDbInfra.PersistentDatabaseService,
	transientDbSvc *tkInfraDb.TransientDatabaseService,
	trailDbSvc *tkInfraDb.TrailDatabaseService,
) *SslController {
	return &SslController{
		persistentDbSvc: persistentDbSvc,
		transientDbSvc:  transientDbSvc,
		sslLiaison: liaison.NewSslLiaison(
			persistentDbSvc, transientDbSvc, trailDbSvc,
		),
		inputReader: tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *SslController) Read(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if requestData["altNames"] != nil {
		requestData["altNames"] = tkPresentation.StringSliceValueObjectParser(
			requestData["altNames"], valueObject.NewSslHostname,
		)
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.sslLiaison.Read(requestData),
	)
}

func (controller *SslController) decodeContent(
	rawContent any,
) (decodedContent string, err error) {
	encodedContent, err := valueObject.NewEncodedContent(rawContent)
	if err != nil {
		return decodedContent, err
	}
	decodedContent, err = encodedContent.DecodeContent()
	if err != nil {
		return decodedContent, errors.New("CannotDecodeContent")
	}

	return decodedContent, nil
}

func (controller *SslController) Create(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if requestData["virtualHostsHostnames"] == nil {
		return tkPresentation.LiaisonApiResponseEmitter(
			echoContext,
			sharedHelper.NewLiaisonResponseNoMessage(
				tkPresentation.LiaisonResponseStatusUserError,
				"VirtualHostHostnameIsRequired",
			),
		)
	}

	requestData["virtualHostsHostnames"] = tkPresentation.StringSliceValueObjectParser(
		requestData["virtualHostsHostnames"], tkValueObject.NewFqdn,
	)

	var err error

	if requestData["encodedCertificate"] != nil {
		requestData["certificate"], err = controller.decodeContent(
			requestData["encodedCertificate"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError,
					"CannotDecodeSslCertificateContent",
				),
			)
		}
	}

	if requestData["encodedKey"] != nil {
		requestData["key"], err = controller.decodeContent(
			requestData["encodedKey"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError,
					"CannotDecodeSslKeyContent",
				),
			)
		}
	}

	if requestData["encodedChainCertificates"] != nil && requestData["encodedChainCertificates"] != "" {
		requestData["chainCertificates"], err = controller.decodeContent(
			requestData["encodedChainCertificates"],
		)
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError,
					"CannotDecodeSslChainCertificatesContent",
				),
			)
		}
	}

	if requestData["chainCertificates"] != nil && requestData["chainCertificates"] == "" {
		requestData["chainCertificates"] = nil
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.sslLiaison.Create(requestData),
	)
}

func (controller *SslController) CreatePubliclyTrusted(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.sslLiaison.CreatePubliclyTrusted(requestData, true),
	)
}

func (controller *SslController) Delete(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.sslLiaison.Delete(requestData),
	)
}

func (controller *SslController) SslCertificateWatchdog() {
	validationIntervalMinutes := 60 / useCase.SslValidationsPerHour

	taskInterval := time.Duration(validationIntervalMinutes) * time.Minute
	timer := time.NewTicker(taskInterval)
	defer timer.Stop()

	vhostQueryRepo := vhostInfra.NewVirtualHostQueryRepo(controller.persistentDbSvc)
	sslQueryRepo := sslInfra.NewSslQueryRepo()
	sslCmdRepo := sslInfra.NewSslCmdRepo(
		controller.persistentDbSvc, controller.transientDbSvc,
	)
	sslWatchdogUseCase := useCase.NewSslCertificateWatchdog(
		vhostQueryRepo, sslQueryRepo, sslCmdRepo,
	)

	for range timer.C {
		sslWatchdogUseCase.Execute()
	}
}
