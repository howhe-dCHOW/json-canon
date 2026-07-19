package canon

import "testing"

func TestCanonicalizeObjectOrder(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "flat", in: `{"b":1,"a":2}`, want: `{"a":2,"b":1}`},
		{name: "nested", in: `{"z":[{"b":1e2,"a":0.50}],"a":true}`, want: `{"a":true,"z":[{"a":0.5,"b":100}]}`},
		{name: "webhook", in: `{"id":"evt_1","data":{"b":2,"a":1},"type":"invoice.paid"}`, want: `{"data":{"a":1,"b":2},"id":"evt_1","type":"invoice.paid"}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Canonicalize([]byte(tc.in), Options{})
			if err != nil {
				t.Fatalf("Canonicalize: %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}

func TestCanonicalNumber(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{in: `1.0`, want: `1`},
		{in: `1e3`, want: `1000`},
		{in: `1E+2`, want: `100`},
		{in: `1.2300e2`, want: `123`},
		{in: `-0`, want: `0`},
		{in: `0.000`, want: `0`},
		{in: `0.0001`, want: `0.0001`},
		{in: `100e-2`, want: `1`},
		{in: `1e-3`, want: `0.001`},
		{in: `12.3400`, want: `12.34`},
		{in: `1e-5`, want: `0.00001`},
		{in: `-1.5e1`, want: `-15`},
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

func TestCanonicalizeRejectsBadInput(t *testing.T) {
	cases := []string{
		`{"a":1} {"b":2}`,
		`{"a":1`,
	}
	for _, in := range cases {
		if _, err := Canonicalize([]byte(in), Options{}); err == nil {
			t.Fatalf("Canonicalize(%q) accepted invalid input", in)
		}
	}
}
