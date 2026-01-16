package helper

import "github.com/gofiber/fiber/v2"

func HandleRequest(c *fiber.Ctx, i interface{}) error {
	if c.Method() == "POST" || c.Method() == "PUT" {
		if err := c.BodyParser(i); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"code":    fiber.StatusBadRequest,
				"success": false,
				"message": "Body parsing error: " + err.Error(),
			})
		}
	} else if c.Method() == "GET" || c.Method() == "DELETE" {
		if err := c.QueryParser(i); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"code":    fiber.StatusBadRequest,
				"success": false,
				"message": "Query parsing error: " + err.Error(),
			})
		}
	}

	return nil
}

type RequestIndexCore struct {
	Page     int      `query:"page"`
	Limit    int      `query:"limit"`
	Search   string   `query:"search"`
	SortBy   string   `query:"sort_by"`
	SortType string   `query:"sort_type"`
	Statuses []string `json:"statuses" query:"statuses"`
	AuthID   string   `query:"auth_id"`
}
