package validator

import (
	"fmt"
	"strings"
)

func ValidateTextField(value string, fieldName string) (string, error) {
	v := strings.TrimSpace(value)
	if len(v) == 0 || len(v) > 200 {
		return "", fmt.Errorf("invalid %s", fieldName)
	}
	return v, nil
}
