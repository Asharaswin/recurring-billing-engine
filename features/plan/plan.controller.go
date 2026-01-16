package plan

type PlanController struct {
	service Service
}

func NewPlanController() Controller {
	return &PlanController{
		service: NewPlanService(),
	}
}
