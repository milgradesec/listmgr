package listmgr

import (
	"bytes"
	"maps"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestWriteDomains(t *testing.T) {
	for _, tc := range []struct {
		name    string
		domains map[string]struct{}
		want    string
	}{
		{name: "empty"},
		{name: "sorted lines", domains: map[string]struct{}{"zzz.example": {}, "aaa.example": {}}, want: "aaa.example\nzzz.example\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := writeDomains(&out, tc.domains); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tc.want {
				t.Fatalf("output = %q; want %q", got, tc.want)
			}
		})
	}
}

func TestOutputStabilityProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		domains := rapid.SliceOfN(rapid.StringMatching("[a-z][a-z0-9]{0,8}\\.example"), 0, 30).Draw(t, "domains")
		permuted := rapid.Permutation(domains).Draw(t, "insertion order")
		set := func(names []string) map[string]struct{} {
			result := make(map[string]struct{})
			for _, name := range names {
				result[name] = struct{}{}
			}
			return result
		}
		var left, right bytes.Buffer
		if err := writeDomains(&left, set(domains)); err != nil {
			t.Fatal(err)
		}
		if err := writeDomains(&right, set(permuted)); err != nil {
			t.Fatal(err)
		}

		want := slices.Sorted(maps.Keys(set(domains)))
		for i := range want {
			want[i] += "\n"
		}
		if left.String() != strings.Join(want, "") || !bytes.Equal(left.Bytes(), right.Bytes()) {
			t.Fatalf("unstable or incorrect output: %q, %q; want %q", left.String(), right.String(), want)
		}
	})
}
