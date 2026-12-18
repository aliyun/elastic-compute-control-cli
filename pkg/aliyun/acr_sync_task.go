package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
)

func (c *OpenAPICaller) isACRSyncTask() bool {
	return c.Resource == "sync-task" && strings.EqualFold(c.Product, "cr")
}

// validateACRSyncTaskInput rejects a malformed sync task ID before any cloud
// call. Only get and cancel address an existing task by ID.
func validateACRSyncTaskInput(action string, input map[string]any) error {
	if action != "get" && action != "cancel" {
		return nil
	}
	id, _ := input["id"].(string)
	if id != "" && !strings.HasPrefix(id, "rst-") {
		return ecerrors.Client("InvalidSyncTaskID", i18n.NewLocalizer("en").Message("InvalidSyncTaskID"), ecerrors.WithField("id"))
	}
	return nil
}

// acrSyncTaskResponseError normalizes cr HTTP200 business codes for the sync
// task resource. Only the documented CancelRepoSyncTask SYNC_TASK_NOT_EXIST
// error maps to NotFound; every other business code (including capability
// codes such as INSATNCE_UNSUPPORT_CAPABILITY) passes through unchanged.
func (c *OpenAPICaller) acrSyncTaskResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	if failed && req.ApiName == "CancelRepoSyncTask" && code == "SYNC_TASK_NOT_EXIST" {
		return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
			ecerrors.WithRequestID(requestID),
			ecerrors.WithRawCause(code, message),
		)
	}
	return openAPIBusinessError(response)
}
