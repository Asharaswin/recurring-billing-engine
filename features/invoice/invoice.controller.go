package invoice

type InvoiceController struct {
	service Service
}

func NewInvoiceController() Controller {
	return &InvoiceController{
		service: NewInvoiceService(),
	}
}
