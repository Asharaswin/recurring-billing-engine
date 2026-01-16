package permission

type PermissionController struct {
	service Service
}

func NewPermissionController() Controller {
	return &PermissionController{
		service: NewPermissionService(),
	}
}
