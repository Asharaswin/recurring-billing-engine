package helper

import "strings"

func Contains(data []string, search string) bool {

	for _, datum := range data {
		search = strings.ToLower(search)
		datum = strings.ToLower(datum)

		if datum == search {
			return true
		}
	}
	return false
}
