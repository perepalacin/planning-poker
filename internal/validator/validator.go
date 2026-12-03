package validator

import (
	"regexp"
	"slices"
)

type ValidatorError map[string]string

// Validator type which contains a map of validation errors
type Validator struct {
	Errors ValidatorError
}

func (v *ValidatorError) Error() string {
	if len(*v) == 0 {
		return ""
	}

	errMsg := ""
	for _, err := range *v {
		errMsg = errMsg + err
	}
	return errMsg
}

// Helper which creates a new Validator instance with an empty errors map
func New() *Validator {
	return &Validator{Errors: make(ValidatorError)}
}

// Returns true if the errors map doesn't contain any entries
func (v *Validator) Valid() bool {
	return len(v.Errors) == 0
}

// Adds an error message to the map (so long as no entry already exists for that given key)
func (v *Validator) AddError(key, message string) {
	if _, exists := v.Errors[key]; !exists {
		v.Errors[key] = message
	}
}

// Adds an error message to the map only if a validation check is not 'ok'
func (v *Validator) Check(ok bool, key, message string) {
	if !ok {
		v.AddError(key, message)
	}
}

// Function which returns true if a specific value is in a list of permitted values
func PermittedValue[T comparable](value T, permittedValues ...T) bool {
	return slices.Contains(permittedValues, value)
}

// Returns true if a string value matches a specific regexp pattern
func Matches(value string, rx *regexp.Regexp) bool {
	return rx.MatchString(value)
}

// Returns true if all values in a slice are unique
func Unique[T comparable](values []T) bool {
	uniqueValues := make(map[T]bool)

	for _, value := range values {
		uniqueValues[value] = true
	}

	return len(values) == len(uniqueValues)
}
