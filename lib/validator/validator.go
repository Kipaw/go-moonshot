package validator

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidateStruct(s any) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return err
	}

	msgs := make([]string, 0, len(ve))
	for _, fe := range ve {
		switch fe.Tag() {
		case "required":
			msgs = append(msgs, fe.Field()+" wajib diisi")
		case "email":
			msgs = append(msgs, fe.Field()+" format tidak valid")
		case "min":
			msgs = append(msgs, fe.Field()+" minimal "+fe.Param()+" karakter")
		case "max":
			msgs = append(msgs, fe.Field()+" maksimal "+fe.Param()+" karakter")
		case "oneof":
			msgs = append(msgs, fe.Field()+" harus salah satu dari: "+fe.Param())
		case "eqfield":
			msgs = append(msgs, fe.Field()+" harus sama dengan "+fe.Param())
		default:
			msgs = append(msgs, fe.Field()+" tidak valid")
		}
	}

	return errors.New(strings.Join(msgs, ", "))
}
