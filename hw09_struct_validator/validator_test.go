package hw09structvalidator

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

type UserRole string

// Test the function on different structures and other types.
type (
	User struct {
		ID     string `json:"id" validate:"len:36"`
		Name   string
		Age    int             `validate:"min:18|max:50"`
		Email  string          `validate:"regexp:^\\w+@\\w+\\.\\w+$"`
		Role   UserRole        `validate:"in:admin,stuff"`
		Phones []string        `validate:"len:11"`
		meta   json.RawMessage //nolint:unused
	}

	App struct {
		Version string `validate:"len:5"`
	}

	Token struct {
		Header    []byte
		Payload   []byte
		Signature []byte
	}

	Response struct {
		Code int    `validate:"in:200,404,500"`
		Body string `json:"omitempty"`
	}
)

func TestValidate(t *testing.T) {
	tests := []struct {
		in          interface{}
		expectedErr error
	}{
		{Token{}, nil},
		{App{"ёжики"}, nil},
		{App{"shorter"}, ErrLength},
		{Response{Code: 404}, nil},
		{Response{Code: 403}, ErrChoice},
		{nil, ErrStruct},
	}

	for i, tt := range tests {
		t.Run(fmt.Sprintf("case %d", i), func(t *testing.T) {
			tt := tt
			t.Parallel()

			if err := Validate(tt.in); !errors.Is(err, tt.expectedErr) {
				t.Errorf("Validate(%v) = %v, want %v", tt.in, err, tt.expectedErr)
			}
		})
	}
}

func TestNestedValidation(t *testing.T) {
	type record struct {
		App    App      `validate:"nested"`
		Scores []int    `validate:"min:0|max:2"`
		Status Response `validate:"nested"`
	}

	good := record{App{"ёжики"}, []int{0, 2}, Response{Code: 200}}
	if err := Validate(good); err != nil {
		t.Fatal(err)
	}

	err := Validate(record{Scores: []int{-1, 3}})
	var issues ValidationErrors

	if !errors.As(err, &issues) || len(issues) != 4 || issues[0].Field != "App.Version" || err.Error() == "" {
		t.Fatal(err)
	}

	for _, target := range []error{ErrLength, ErrRange, ErrChoice} {
		if !errors.Is(err, target) {
			t.Error(target)
		}
	}

	if !errors.Is(Validate(User{Phones: []string{"1", "2"}}), ErrPattern) {
		t.Error("pattern")
	}
}

func TestBadRules(t *testing.T) {
	for _, v := range []any{
		struct {
			X string `validate:"regexp:["`
		}{},
		struct {
			X int `validate:"min:a"`
		}{},
		struct {
			X []int `validate:"in:1,a"`
		}{},
		struct {
			X string `validate:"bad"`
		}{},
		struct {
			X bool `validate:"len:1"`
		}{},
	} {
		if err := Validate(v); !errors.Is(err, ErrRule) {
			t.Errorf("%T: %v", v, err)
		}
	}
}

func TestSliceErrorPaths(t *testing.T) {
	input := struct {
		Phones []string `validate:"len:2"`
		Scores []int    `validate:"min:0"`
	}{[]string{"12", "3", "4"}, []int{-1, 0}}

	var issues ValidationErrors
	if !errors.As(Validate(input), &issues) || len(issues) != 3 {
		t.Fatal(issues)
	}

	for i, want := range []string{"Phones[1]", "Phones[2]", "Scores[0]"} {
		if issues[i].Field != want {
			t.Errorf("получено %s, ожидалось %s", issues[i].Field, want)
		}
	}
}
