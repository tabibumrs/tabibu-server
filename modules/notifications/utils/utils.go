package utils

import "github.com/tabibumrs/tabibu-server/modules/notifications/models"

func ConstructActionPayload(actionType, module string, params map[string]any) *models.NotificationAction {
	return &models.NotificationAction{
		ActionType: actionType,
		Module:     module,
		Params:     params,
	}
}

func NavigateTo(module string, params map[string]any) *models.NotificationAction {
	return ConstructActionPayload("navigate", module, params)
}
