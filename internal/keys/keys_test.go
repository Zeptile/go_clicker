package keys

import "testing"

func TestParseSpec_Fixed(t *testing.T) {
	s, err := ParseSpec("E:500")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Key != "e" || s.MinMs != 500 || s.MaxMs != 500 || s.Random() {
		t.Errorf("unexpected spec: %+v", s)
	}
}

func TestParseSpec_Random(t *testing.T) {
	s, err := ParseSpec("i:200-350")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Key != "i" || s.MinMs != 200 || s.MaxMs != 350 || !s.Random() {
		t.Errorf("unexpected spec: %+v", s)
	}
}

func TestParseSpec_ColonKey(t *testing.T) {
	s, err := ParseSpec(";:100")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Key != ";" {
		t.Errorf("expected key ';', got %q", s.Key)
	}
}

func TestParseSpec_Invalid(t *testing.T) {
	cases := []string{
		"",
		"e",
		"e:",
		":100",
		"e:abc",
		"e:0",
		"e:-5",
		"e:300-200",
		"e:200-200",
		"e:a-200",
		"notakey:100",
	}
	for _, c := range cases {
		if _, err := ParseSpec(c); err == nil {
			t.Errorf("expected error for %q", c)
		}
	}
}
