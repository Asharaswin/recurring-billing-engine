package helper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func ApiHelper[T any](url string, method string, header map[string]interface{}, body []byte) (T, error) {
	var result T

	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return result, err
	}

	SetHeader(header, req)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}

	defer resp.Body.Close()

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return result, err
	}

	if resp.StatusCode > 299 {
		return result, fmt.Errorf("received non-200 response code: %d", resp.StatusCode)
	}

	return result, nil
}

func SetHeader(headerData map[string]interface{}, req *http.Request) {
	req.Header.Set("Content-Type", "application/json")

	for key, data := range headerData {

		if key == "basic_auth" {
			pair := strings.SplitN(string(data.(string)), ":", 2)
			req.SetBasicAuth(pair[0], pair[1])
		} else {
			req.Header.Set(key, data.(string))
		}
	}
}
