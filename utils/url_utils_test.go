package utils

import "testing"

func TestCleanCanonical(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"https://BYFOOD.com/food-EXPeriences?query=abc/", "https://BYFOOD.com/food-EXPeriences"},
		{"http://example.com/path/", "http://example.com/path"},
		{"http://example.com/", "http://example.com/"},
	}

	for _, tc := range tests {
		got, err := CleanCanonical(tc.in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != tc.want {
			t.Fatalf("CleanCanonical(%q) = %q; want %q", tc.in, got, tc.want)
		}
	}
}

func TestApplyRedirection(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"https://BYFOOD.com/food-EXPeriences?query=abc/", "https://www.byfood.com/food-experiences"},
		{"http://byfood.com/FOO/Bar/", "https://www.byfood.com/foo/bar"},
	}
	for _, tc := range tests {
		got, err := ApplyRedirection(tc.in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != tc.want {
			t.Fatalf("ApplyRedirection(%q) = %q; want %q", tc.in, got, tc.want)
		}
	}
}

func TestProcessURL_All(t *testing.T) {
	in := "https://BYFOOD.com/food-EXPeriences?query=abc/"
	want := "https://www.byfood.com/food-experiences"
	got, err := ProcessURL(in, OpAll)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("ProcessURL(all) = %q; want %q", got, want)
	}
}
