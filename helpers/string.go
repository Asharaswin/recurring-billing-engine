package helper

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"
const numberBytes = "1234567890"
const booleanBytes = "01"

func GenerateRandomString(length int) string {
	random := make([]byte, length)
	for i := range random {
		random[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	return string(random)
}

func GenerateRandomnumber(length int) string {
	random := make([]byte, length)
	for i := range random {
		random[i] = numberBytes[rand.Intn(len(numberBytes))]
	}
	return string(random)
}

func RandomBool(length int) bool {
	numberOne := booleanBytes[rand.Intn(len(booleanBytes))]
	return numberOne == '1'
}

func RemoveSpace(str string) string {
	return strings.ReplaceAll(str, " ", "")
}

func ExtractAlertExternalIdentity(str string) string {
	re := regexp.MustCompile(`\[(\w+)\]`)
	match := re.FindStringSubmatch(str)

	if len(match) >= 2 {
		number := match[1]
		return number
	}

	return ""
}

func TrimText(text *string, maxLength int) string {
	if text == nil || maxLength <= 0 {
		return ""
	}

	if len(*text) <= maxLength {
		return *text
	}

	return (*text)[:maxLength] + "..."
}

func StringContains(slice []string, str string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}

func GenerateInvoiceNumber(userID uint64, userPackage bool, paymentType string) (string, error) {
	prefix := "IMV1"
	if userPackage {
		prefix = "IMP1"
	}

	now := GetCurrentTimeInJakarta()
	timestamp := strconv.FormatInt(now.Unix(), 10)

	paymentMap := map[string]int{
		"free":      0,
		"bca":       1,
		"bni":       2,
		"bri":       3,
		"mandiri":   4,
		"permata":   5,
		"cimb":      6,
		"qris":      7,
		"gopay":     8,
		"shopeepay": 9,
		"cc":        10,
	}

	paymentNumber, ok := paymentMap[strings.ToLower(paymentType)]
	if !ok {
		return "", fmt.Errorf("invalid payment type: %s", paymentType)
	}

	invoiceNumber := fmt.Sprintf("%s-%d-%s-%d", prefix, paymentNumber, timestamp, userID)
	return invoiceNumber, nil
}

func MappingOneNotificationBody(message, key, value string) string {
	message = strings.Replace(message, key, value, 1)
	return message
}

func MapNotificationVariables(message string, activityData string) string {
	// Mendefinisikan peta asosiatif yang menghubungkan type dengan pasangan variabel dan field JSON.
	typeVariableMapping := map[string]string{
		"{notif}":                       "notif",
		"{counseling_with_name}":        "counseling_with_name",
		"{name}":                        "name",
		"{notif_type}":                  "notif_type",
		"{email}":                       "email",
		"{invoice_number}":              "invoice_number",
		"{transaction_id}":              "transaction_id",
		"{passcode}":                    "passcode",
		"{counselor_name}":              "counselor_name",
		"{counseling_method}":           "counseling_method",
		"{counseling_type}":             "counseling_type",
		"{counseling_status}":           "counseling_status",
		"{counseling_date}":             "counseling_date",
		"{counseling_time_start}":       "counseling_time_start",
		"{counseling_time_end}":         "counseling_time_end",
		"{counseling_location_name}":    "counseling_time_end",
		"{counseling_location_address}": "counseling_time_end",
		"{counseling_location_city}":    "counseling_location_city",
		"{counseling_duration}":         "counseling_duration",
		"{counseling_problem}":          "counseling_problem",
		"{counseling_user_type}":        "counseling_user_type",
		"{counseling_category_name}":    "counseling_category_name",
		"{reschedule_reason}":           "reschedule_reason",
	}

	// Unmarshal data JSON ke dalam map untuk mempermudah pencarian nilai.
	var dataMap map[string]interface{}
	if err := json.Unmarshal([]byte(activityData), &dataMap); err != nil {
		fmt.Printf("failed to unmarshal activity data: %v\n", err)
		return message
	}

	// Lakukan penggantian variabel dalam pesan berdasarkan mapping.
	for variable, jsonField := range typeVariableMapping {
		if value, exists := dataMap[jsonField]; exists {
			message = strings.Replace(message, variable, fmt.Sprintf("%v", value), -1)
		}
	}

	return message
}

func StructToMap(v interface{}) map[string]string {
	result := make(map[string]string)
	val := reflect.ValueOf(v)
	typ := reflect.TypeOf(v)

	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		jsonTag := field.Tag.Get("json")

		// Gunakan nama field jika tag JSON kosong
		if jsonTag == "" {
			jsonTag = field.Name
		}

		fieldValue := val.Field(i).Interface()

		// Hanya menyimpan field yang bertipe string
		if strValue, ok := fieldValue.(string); ok {
			result[jsonTag] = strValue
		}
	}

	return result
}

func ConvertToString(value interface{}) string {
	switch v := value.(type) {
	case int:
		return strconv.Itoa(v)
	case int8, int16, int32, int64:
		return fmt.Sprintf("%d", v)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", v)
	case float32, float64:
		return fmt.Sprintf("%.0f", v)
	case string:
		return v
	default:
		return ""
	}
}
