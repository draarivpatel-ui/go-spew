package spew_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/davecgh/go-spew/spew"
)

type namedMapWithStringer map[int]int

func (m namedMapWithStringer) String() string {
	return fmt.Sprintf("named map stringer with %d entries", len(m))
}

func TestNamedMapStringer(t *testing.T) {
	out := spew.Sdump(namedMapWithStringer{1: 2})
	if strings.Contains(out, "PANIC") {
		t.Fatalf("unexpected panic while dumping a named map with a String method: %s", out)
	}
	if !strings.Contains(out, "named map stringer with 1 entries") {
		t.Fatalf("String method was not called: %s", out)
	}
}

type ptrMapStringer map[int]int

func (m *ptrMapStringer) String() string {
	return fmt.Sprintf("ptr map stringer with %d entries", len(*m))
}

type ptrSliceStringer []int

func (s *ptrSliceStringer) String() string {
	return fmt.Sprintf("ptr slice stringer with %d entries", len(*s))
}

type chanStringer chan int

func (c chanStringer) String() string {
	return fmt.Sprintf("chan stringer with cap %d", cap(c))
}

type mapStructStringer struct{ m map[int]int }

func (s mapStructStringer) String() string {
	return fmt.Sprintf("map struct stringer with %d entries", len(s.m))
}

func TestStringerReceivers(t *testing.T) {
	m := ptrMapStringer{1: 2}
	s := ptrSliceStringer{1}
	tests := []struct {
		name   string
		in     interface{}
		want   string
		unsafe bool // needs access to the unsafe package
	}{
		{"pointer to map", &m, "<*>ptr map stringer with 1 entries", false},
		{"map by value", m, "ptr map stringer with 1 entries", true},
		{"pointer to slice", &s, "<*>ptr slice stringer with 1 entries", false},
		{"slice by value", s, "ptr slice stringer with 1 entries", true},
		{"slice element", []ptrSliceStringer{s}, "[ptr slice stringer with 1 entries]", false},
		{"chan", make(chanStringer, 3), "chan stringer with cap 3", false},
		{"struct holding only a map", mapStructStringer{map[int]int{1: 2}}, "map struct stringer with 1 entries", false},
		{"unexported map field", struct{ m namedMapWithStringer }{namedMapWithStringer{1: 2}}, "{named map stringer with 1 entries}", true},
	}
	for _, test := range tests {
		if test.unsafe && spew.UnsafeDisabled {
			continue
		}
		if got := spew.Sprint(test.in); got != test.want {
			t.Errorf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
}
