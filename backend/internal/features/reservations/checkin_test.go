package reservations

import "testing"

func TestFolioFromCode(t *testing.T) {
	f := "0b4c2a5e-1d2f-4a6b-9c8d-7e6f5a4b3c2d"
	cases := map[string]string{
		"https://lugano.mx/ticket/" + f:        f,
		"  " + f + "  ":                        f,
		"0B4C2A5E-1D2F-4A6B-9C8D-7E6F5A4B3C2D": f,
		"hola":                                 "",
	}
	for in, want := range cases {
		if got := FolioFromCode(in); got != want {
			t.Errorf("FolioFromCode(%q) = %q, quería %q", in, got, want)
		}
	}
}
