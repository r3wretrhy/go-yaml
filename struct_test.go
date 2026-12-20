package yaml_test

import (
	"testing"

	"github.com/goccy/go-yaml"
)

func TestInlineFieldDoesNotConflictWithSameRenderName(t *testing.T) {
	type Metadata struct {
		ID string `yaml:"id"`
	}
	type Document struct {
		Metadata `yaml:",inline"`
		Label    string `yaml:"metadata"`
	}

	t.Run("unmarshal", func(t *testing.T) {
		var doc Document
		if err := yaml.Unmarshal([]byte("id: abc\nmetadata: v1\n"), &doc); err != nil {
			t.Fatalf("unexpected unmarshal error: %v", err)
		}
		if doc.ID != "abc" || doc.Label != "v1" {
			t.Fatalf("unexpected decoded document: %+v", doc)
		}
	})

	t.Run("marshal", func(t *testing.T) {
		in := Document{
			Metadata: Metadata{ID: "abc"},
			Label:    "v1",
		}
		out, err := yaml.Marshal(in)
		if err != nil {
			t.Fatalf("unexpected marshal error: %v", err)
		}
		var roundTrip Document
		if err := yaml.Unmarshal(out, &roundTrip); err != nil {
			t.Fatalf("unexpected round-trip unmarshal error: %v (yaml: %s)", err, string(out))
		}
		if roundTrip != in {
			t.Fatalf("round-trip mismatch: got %+v, want %+v", roundTrip, in)
		}
	})

	t.Run("duplicate non-inline field name still errors", func(t *testing.T) {
		type Bad struct {
			A string `yaml:"same"`
			B string `yaml:"same"`
		}
		var bad Bad
		if err := yaml.Unmarshal([]byte("same: x\n"), &bad); err == nil {
			t.Fatal("expected duplicate field name error, got nil")
		}
	})
}
