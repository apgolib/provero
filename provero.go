package provero

import "reflect"

type FieldError struct {
	Error error
	Path  []string
}

type Checkable interface {
	CheckAll() []FieldError
}

// Prove recursively traverses the given value and validates any Checkable fields.
// It returns true if no validation errors were found, and false otherwise.
func Prove(v any, errs *[]FieldError, path ...string) (result bool) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}

	result = true

	// Skip invalid (e.g., nil) values.
	if !rv.IsValid() {
		return
	}

	// Recursively check all fields of a struct.
	if rv.Kind() == reflect.Struct {
		rt := rv.Type()
		for i := 0; i < rv.NumField(); i++ {
			fieldVal := rv.Field(i)
			fieldType := rt.Field(i)
			newPath := append(append([]string(nil), path...), fieldType.Name)
			result = Prove(fieldVal.Interface(), errs, newPath...)
		}
	}

	// If everything so far is valid, run the object's own validation logic if it implements Checkable
	if result {
		if multi, ok := v.(Checkable); ok {
			for _, e := range multi.CheckAll() {
				result = false
				*errs = append(*errs, FieldError{
					Error: e.Error,
					Path:  append(append([]string(nil), path...), e.Path...),
				})
			}
		}
	}

	return
}
