package helper

import (
	"math"
	"strconv"
)

type Response struct {
	Code    int         `json:"code"`
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

type IndexResponse struct {
	Code      int                  `json:"code"`
	Success   bool                 `json:"success"`
	Message   string               `json:"message"`
	Data      interface{}          `json:"data"`
	Metdadata PaginateDataResponse `json:"metadata"`
}

type AuthResponse struct {
	Code         int         `json:"code"`
	Success      bool        `json:"success"`
	Message      string      `json:"message"`
	AccessToken  string      `json:"token"`
	RefreshToken string      `json:"refresh_token"`
	Data         interface{} `json:"data"`
}

type NewTokenResponse struct {
	Code        int    `json:"code"`
	Success     bool   `json:"success"`
	Message     string `json:"message"`
	AccessToken string `json:"token"`
}

type ValidatorError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Value   string `json:"value"`
	Message string `json:"message"`
}

type PaginateDataResponse struct {
	CurrentPage  int     `json:"current_page"`
	From         int     `json:"from"`
	LastPage     int     `json:"last_page"`
	FirstPageUrl string  `json:"first_page_url"`
	NextPageUrl  *string `json:"next_page_url"`
	Path         string  `json:"path"`
	PerPage      string  `json:"per_page"`
	PrevPageUrl  *string `json:"prev_page_url"`
	LastPageUrl  string  `json:"last_page_url"`
	To           int     `json:"to"`
	Total        int     `json:"total"`
}

func ProcessMetadataReponse(currentPage, totalData, perPage int, path, url string) PaginateDataResponse {
	totalPage := int(math.Ceil(float64(totalData) / float64(perPage)))

	response := PaginateDataResponse{
		CurrentPage:  currentPage,
		FirstPageUrl: path + url + "?page=1",
		LastPage:     totalPage,
		LastPageUrl:  path + url + "?page=" + strconv.Itoa(totalPage),
		Path:         path + url,
		PerPage:      strconv.Itoa(perPage),
		Total:        totalData,
	}

	if currentPage <= totalPage {
		dataStart := ((currentPage - 1) * perPage)
		dataEnd := dataStart + perPage
		dataStart++

		if dataEnd > totalData {
			dataEnd = totalData
		}

		response.From = dataStart
		response.To = dataEnd
	}

	if currentPage < totalPage {
		page := path + url + "?page=" + strconv.Itoa(currentPage+1)
		response.NextPageUrl = &page
	}

	if currentPage > 1 {
		page := path + url + "?page=" + strconv.Itoa(currentPage-1)
		response.PrevPageUrl = &page
	}

	return response
}
