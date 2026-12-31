package server

import (
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

type validateTestBody struct {
	Valid
	Account string `validate:"max=5"`
	Count   int    `validate:"max=5"`
}

func TestValidateErrorValue(t *testing.T) {
	tests := []struct {
		name string
		body validateTestBody
		want string
	}{
		{"短字串照原樣", validateTestBody{Account: "abcdef"}, "[Account]: 'abcdef' | Needs to implement 'max=5'"},
		{"數字照原樣", validateTestBody{Count: 6}, "[Count]: '6' | Needs to implement 'max=5'"},
		{"長字串截短", validateTestBody{Account: strings.Repeat("a", 1<<20)}, "[Account]: '" + strings.Repeat("a", 200) + "...' | Needs to implement 'max=5'"},
		{"不切壞中文字", validateTestBody{Account: strings.Repeat("帳", 1000)}, "[Account]: '" + strings.Repeat("帳", 66) + "...' | Needs to implement 'max=5'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate([]reflect.Value{reflect.ValueOf(&tt.body)})
			if err == nil {
				t.Fatal("want error")
			}
			if got := err.Error(); got != tt.want || !utf8.ValidString(got) {
				t.Errorf("got %d bytes: %.120s", len(got), got)
			}
		})
	}
}
