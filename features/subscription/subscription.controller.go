package subscription

type SubscriptionController struct {
	service Service
}

func NewSubscriptionController() Controller {
	return &SubscriptionController{
		service: NewSubscriptionService(),
	}
}
