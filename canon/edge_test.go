package canon

import "testing"

func TestCanonicalNumberEdges(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{in: `10.0`, want: `10`},
		{in: `100e-1`, want: `10`},
		{in: `0.0100`, want: `0.01`},
		{in: `-0.000`, want: `0`},
		{in: `2.5e-3`, want: `0.0025`},
	}
	for _, tc := range cases {
		got, err := canonicalNumber(tc.in)
		if err != nil {
			t.Fatalf("canonicalNumber(%s): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("canonicalNumber(%s) = %s want %s", tc.in, got, tc.want)
		}
	}
}

func TestCanonicalizeNestedArrays(t *testing.T) {
	got, err := Canonicalize([]byte(`{"b":[3,{"d":4,"c":5}],"a":[]}`), Options{})
	if err != nil {
		t.Fatalf("Canonicalize: %v", err)
	}
	want := `{"a":[],"b":[3,{"c":5,"d":4}]}`
	if string(got) != want {
		t.Fatalf("got %s want %s", got, want)
	}
}
