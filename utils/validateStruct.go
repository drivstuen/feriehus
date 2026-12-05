package utils

import "github.com/go-playground/validator/v10"

type Validator struct {
	Validator *validator.Validate
}

func (val *Validator) VerifyStruct(s interface{}) error {
	validate := validator.New()

	err := validate.Struct(s)
	if err != nil {
		return err
	}

	return nil
}
