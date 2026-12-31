package handler

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// bindErrorMessage returns a readable message when a request text or list field is over
// its `max` tag, and fallback for any other bind error.
func bindErrorMessage(err error, fallback string) string {
	var fields validator.ValidationErrors
	if !errors.As(err, &fields) {
		return fallback
	}
	for _, f := range fields {
		if f.Tag() != "max" {
			continue
		}
		// DTO field names are the JSON names with an upper-case first letter.
		name := strings.ToLower(f.Field()[:1]) + f.Field()[1:]
		switch f.Kind() {
		case reflect.String:
			return fmt.Sprintf("%s must be at most %s characters", name, f.Param())
		case reflect.Slice:
			return fmt.Sprintf("%s must have at most %s items", name, f.Param())
		}
	}
	return fallback
}
