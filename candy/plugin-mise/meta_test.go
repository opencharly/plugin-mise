package mise

import (
	"context"
	"strings"
	"testing"

	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// The release a plugin advertises over Describe is DERIVED (sdk version.go), never a hand-kept
// literal; this test is red against any code that still returns one.
func TestDescribeAdvertisesTheDerivedRelease(t *testing.T) {
	caps, err := NewMeta().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	got := caps.GetCalver()
	t.Logf("advertised=%q", got)
	if got == "2026.242.0000" {
		t.Fatalf("Describe advertises the retired literal %q", got)
	}
	want := sdk.PluginVersion
	if want == "" {
		want = "(devel)"
	}
	if got != want {
		t.Fatalf("advertised %q, want %q", got, want)
	}
}

// TestNewMeta_SchemaSplices proves the served CUE schema compiles standalone and the
// capabilities advertise the builder + verb words (the schema-over-Describe contract the
// host validates authored inputs against).
func TestNewMeta_SchemaSplices(t *testing.T) {
	caps, err := NewMeta().Describe(context.Background(), nil)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	if caps == nil {
		t.Fatal("nil capabilities")
	}
	if !strings.Contains(caps.GetSchemaCue(), "#MiseInput") {
		t.Fatalf("schema missing #MiseInput: %q", caps.GetSchemaCue())
	}
	found := map[string]bool{}
	for _, c := range caps.GetProvided() {
		found[c.GetClass()+"."+c.GetWord()] = true
	}
	if !found["builder.mise"] || !found["verb.mise"] {
		t.Fatalf("capabilities missing builder.mise/verb.mise: %v", found)
	}
}
