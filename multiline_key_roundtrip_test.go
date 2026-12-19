package yaml_test

import (
	"testing"

	"github.com/goccy/go-yaml"
)

func TestMultilineStringMapKeyRoundTrip(t *testing.T) {
	cases := []map[string]string{
		{"a\nb": "v"},
		{"a\nb\nc": "v"},
		{"a\n": "v"},
		{"line1\n\nline2": "v"},
		{"a\r\nb": "v"},
		{"plain": "v", "with\nnewline": "w"},
	}
	for _, in := range cases {
		b, err := yaml.Marshal(in)
		if err != nil {
			t.Fatalf("Marshal(%q): %v", in, err)
		}
		var out map[string]string
		if err := yaml.Unmarshal(b, &out); err != nil {
			t.Fatalf("Unmarshal(%q) of %q: %v", in, string(b), err)
		}
		if len(out) != len(in) {
			t.Fatalf("round trip of %q via %q: got %q", in, string(b), out)
		}
		for k, v := range in {
			if got, ok := out[k]; !ok || got != v {
				t.Fatalf("round trip of %q via %q: got %q", in, string(b), out)
			}
		}
	}

	// MapSlice keeps insertion order and uses the same key encoding path.
	ms := yaml.MapSlice{{Key: "a\nb", Value: 1}}
	b, err := yaml.Marshal(ms)
	if err != nil {
		t.Fatal(err)
	}
	var out yaml.MapSlice
	if err := yaml.Unmarshal(b, &out); err != nil {
		t.Fatalf("Unmarshal MapSlice from %q: %v", string(b), err)
	}
	if len(out) != 1 || out[0].Key != "a\nb" {
		t.Fatalf("MapSlice round trip via %q: got %#v", string(b), out)
	}
}
