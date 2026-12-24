package apiController

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/goinfinite/os/src/domain/useCase"
	"github.com/goinfinite/os/src/domain/valueObject"
	internalDbInfra "github.com/goinfinite/os/src/infra/internalDatabase"
	scheduledTaskInfra "github.com/goinfinite/os/src/infra/scheduledTask"
	"github.com/goinfinite/os/src/presentation/liaison"
	sharedHelper "github.com/goinfinite/os/src/presentation/shared/helper"
	tkPresentation "github.com/goinfinite/tk/src/presentation"
	"github.com/labstack/echo/v4"
)

type ScheduledTaskController struct {
	scheduledTaskLiaison *liaison.ScheduledTaskLiaison
	persistentDbSvc      *internalDbInfra.PersistentDatabaseService
	inputReader          tkPresentation.ApiRequestInputReader
}

func NewScheduledTaskController(
	persistentDbSvc *internalDbInfra.PersistentDatabaseService,
) *ScheduledTaskController {
	return &ScheduledTaskController{
		scheduledTaskLiaison: liaison.NewScheduledTaskLiaison(persistentDbSvc),
		persistentDbSvc:      persistentDbSvc,
		inputReader:          tkPresentation.ApiRequestInputReader{},
	}
}

func (controller *ScheduledTaskController) parseTaskTags(
	rawTags any,
) ([]valueObject.ScheduledTaskTag, error) {
	taskTags := []valueObject.ScheduledTaskTag{}

	rawTagsStr, assertOk := rawTags.(string)
	if !assertOk {
		return taskTags, errors.New("InvalidTaskTagsStructure")
	}

	for rawTagIndex, rawTag := range strings.Split(rawTagsStr, ";") {
		taskTag, err := valueObject.NewScheduledTaskTag(rawTag)
		if err != nil {
			slog.Debug("InvalidTaskTag", slog.Int("tagIndex", rawTagIndex))
			continue
		}
		taskTags = append(taskTags, taskTag)
	}

	return taskTags, nil
}

func (controller *ScheduledTaskController) Read(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	if _, exists := requestData["taskTags"]; exists {
		taskTags, err := controller.parseTaskTags(requestData["taskTags"])
		if err != nil {
			return tkPresentation.LiaisonApiResponseEmitter(
				echoContext,
				sharedHelper.NewLiaisonResponseNoMessage(
					tkPresentation.LiaisonResponseStatusUserError, err.Error(),
				),
			)
		}
		requestData["taskTags"] = taskTags
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.scheduledTaskLiaison.Read(requestData),
	)
}

func (controller *ScheduledTaskController) Update(echoContext echo.Context) error {
	requestData, requestParsingErr := controller.inputReader.Reader(echoContext)
	if requestParsingErr != nil {
		return requestParsingErr
	}

	return tkPresentation.LiaisonApiResponseEmitter(
		echoContext, controller.scheduledTaskLiaison.Update(requestData),
	)
}

func (controller *ScheduledTaskController) Run() {
	timer := time.NewTicker(
		time.Duration(int64(useCase.ScheduledTasksRunIntervalSecs)) * time.Second,
	)
	defer timer.Stop()

	scheduledTaskQueryRepo := scheduledTaskInfra.NewScheduledTaskQueryRepo(
		controller.persistentDbSvc,
	)
	scheduledTaskCmdRepo := scheduledTaskInfra.NewScheduledTaskCmdRepo(
		controller.persistentDbSvc,
	)
	for range timer.C {
		go useCase.RunScheduledTasks(scheduledTaskQueryRepo, scheduledTaskCmdRepo)
	}
}
