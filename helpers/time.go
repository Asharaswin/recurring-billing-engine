package helper

import (
	"time"
)

const (
	TIME_LAYOUT string = "15:04:05"
)

func GetLocation() *time.Location {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return nil
	}

	return location
}

func GetCurrentDayInJakarta() (string, error) {
	time := GetCurrentTimeInJakarta()
	return time.Weekday().String(), nil
}

func GetCurrentTimeInJakarta() time.Time {
	nowUTC := time.Now().UTC()
	locationJakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return nowUTC
	}
	return nowUTC.In(locationJakarta)
}

func TranslateTimeToRange(time string) (string, string) {
	if time == "morning" {
		return "00:00", "11:59"
	} else if time == "afternoon" {
		return "12:00", "17:59"
	} else if time == "evening" {
		return "18:00", "23:59"
	}

	return "00:00", "23:59"
}
