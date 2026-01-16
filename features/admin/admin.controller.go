package admin

type AdminController struct {
	service Service
}

func NewAdminController() Controller {
	return &AdminController{
		service: NewAdminService(),
	}
}
