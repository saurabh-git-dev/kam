package app

import (
	"errors"
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestErrorText(t *testing.T) {
	for _, test := range []struct {
		err  error
		want string
	}{
		{errors.New("the mail server refused it"), "the mail server refused it"},
		{&url.Error{Op: "Post", URL: "https://push.example.test/send/private-device-id?key=1", Err: errors.New("connection refused")}, "push.example.test: connection refused"},
		{errors.New(`see https://hooks.example.test/services/T0/B0/hidden?x=1 for more`), "see https://hooks.example.test for more"},
		{errors.New("password=hunter2-and-more was refused"), "password=[secret removed] was refused"},
	} {
		if got := ErrorText(test.err); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
	if got := ErrorText(errors.New(strings.Repeat("é", 900))); utf8.RuneCountInString(got) > 501 || !utf8.ValidString(got) {
		t.Errorf("a long error stayed long: %d", utf8.RuneCountInString(got))
	}
}
