package hw09structvalidator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	ErrStruct  = errors.New("expected struct")
	ErrRule    = errors.New("invalid validation rule")
	ErrLength  = errors.New("invalid length")
	ErrPattern = errors.New("pattern mismatch")
	ErrRange   = errors.New("outside allowed range")
	ErrChoice  = errors.New("not an allowed value")
)

type ValidationError struct {
	Field string
	Err   error
}

type ValidationErrors []ValidationError

// Unwrap возвращает отдельные ошибки проверки для errors.Is и errors.As.
func (v ValidationErrors) Unwrap() []error {
	result := make([]error, len(v))

	for i, e := range v {
		result[i] = fmt.Errorf("%s: %w", e.Field, e.Err)
	}

	return result
}

// Error объединяет сообщения о нарушениях в одну строку.
func (v ValidationErrors) Error() string {
	if len(v) == 0 {
		return ""
	}

	return errors.Join(v.Unwrap()...).Error()
}

// Validate проверяет поля структуры по тегам validate и собирает найденные нарушения.
func Validate(v interface{}) error {
	var failures ValidationErrors

	if err := walk(reflect.ValueOf(v), "", &failures); err != nil {
		return err
	}

	if len(failures) > 0 {
		return failures
	}

	return nil
}

// walk обходит поля структуры и добавляет имена вложенных полей к пути ошибки.
func walk(v reflect.Value, prefix string, failures *ValidationErrors) error {
	if v.Kind() != reflect.Struct {
		return ErrStruct
	}

	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		tag, ok := f.Tag.Lookup("validate")
		if !ok || !f.IsExported() {
			continue
		}

		name := prefix + f.Name
		field := v.Field(i)

		if tag == "nested" {
			if err := walk(field, name+".", failures); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}

			continue
		}

		if err := validateField(field, name, tag, failures); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}

	return nil
}

type check func(reflect.Value) error

// validateField проверяет поле по правилам из его тега.
func validateField(v reflect.Value, name, tag string, failures *ValidationErrors) error {
	typ := v.Type()

	if typ.Kind() == reflect.Slice {
		typ = typ.Elem()
	}

	for _, raw := range strings.Split(tag, "|") {
		key, arg, ok := strings.Cut(raw, ":")
		if !ok {
			return fmt.Errorf("%w: %s", ErrRule, raw)
		}

		test, err := compile(typ.Kind(), key, arg)
		if err != nil {
			return fmt.Errorf("%w: %s: %w", ErrRule, raw, err)
		}

		apply := func(x reflect.Value, index int) {
			if problem := test(x); problem != nil {
				path := name
				if index >= 0 {
					path = fmt.Sprintf("%s[%d]", name, index)
				}

				*failures = append(*failures, ValidationError{path, fmt.Errorf("%s: %w", raw, problem)})
			}
		}

		if v.Kind() == reflect.Slice {
			for i := 0; i < v.Len(); i++ {
				apply(v.Index(i), i)
			}
		} else {
			apply(v, -1)
		}
	}

	return nil
}

// compile подбирает проверку по типу значения и названию правила.
func compile(kind reflect.Kind, key, arg string) (check, error) {
	if kind == reflect.Int {
		return numberRule(key, arg)
	}

	if kind != reflect.String {
		return nil, ErrRule
	}

	switch key {
	case "len":
		n, err := strconv.Atoi(arg)
		if err != nil || n < 0 {
			return nil, ErrRule
		}
		return predicate(ErrLength, func(v reflect.Value) bool { return utf8.RuneCountInString(v.String()) == n }), nil
	case "regexp":
		re, err := regexp.Compile(arg)
		if err != nil {
			return nil, err
		}
		return predicate(ErrPattern, func(v reflect.Value) bool { return re.MatchString(v.String()) }), nil
	case "in":
		options := strings.Split(arg, ",")
		return predicate(ErrChoice, func(v reflect.Value) bool { return slices.Contains(options, v.String()) }), nil
	}

	return nil, ErrRule
}

// numberRule строит проверку для целых чисел.
func numberRule(key, arg string) (check, error) {
	if key == "in" {
		options := map[int64]bool{}

		for _, s := range strings.Split(arg, ",") {
			n, err := strconv.ParseInt(s, 10, 0)
			if err != nil {
				return nil, err
			}

			options[n] = true
		}

		return predicate(ErrChoice, func(v reflect.Value) bool { return options[v.Int()] }), nil
	}

	bound, err := strconv.ParseInt(arg, 10, 0)
	if err != nil {
		return nil, err
	}

	switch key {
	case "min":
		return predicate(ErrRange, func(v reflect.Value) bool { return v.Int() >= bound }), nil
	case "max":
		return predicate(ErrRange, func(v reflect.Value) bool { return v.Int() <= bound }), nil
	}

	return nil, ErrRule
}

// predicate превращает условие в проверку, которая возвращает ошибку, если условие не выполнено.
func predicate(problem error, valid func(reflect.Value) bool) check {
	return func(v reflect.Value) error {
		if !valid(v) {
			return problem
		}

		return nil
	}
}
