package http

import (
	"reflect"
	"testing"
)

func TestParseAllowedOrigins(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", []string{defaultAllowedOrigin}},
		{" , ", []string{defaultAllowedOrigin}},
		{"https://a.com", []string{"https://a.com"}},
		{" https://a.com/ , https://b.com ,", []string{"https://a.com", "https://b.com"}},
	}
	for _, c := range cases {
		if got := ParseAllowedOrigins(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParseAllowedOrigins(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}
