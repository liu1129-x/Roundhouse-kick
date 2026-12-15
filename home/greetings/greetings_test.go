package greetings

import (
	"regexp"
	"testing"
)

func TestHelloName(t *testing.T) {
	name := "我是小王"
	want := regexp.MustCompile(name)
	msg, err := Hello("我是小王")
	if !want.MatchString(msg) || err != nil {
		t.Errorf(`Hello("我是小王") = %q, %v, want match for %#q, nil`, msg, err, want)
	}
}

func TestHelloEmpty(t *testing.T) {
	msg, err := Hello("")
	if msg != "" || err == nil {
		t.Errorf(`Hello("") = %q, %v, want "", error`, msg, err)
	}
}
