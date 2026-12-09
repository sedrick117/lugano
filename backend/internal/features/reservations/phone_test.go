package reservations

import "testing"

func TestPhone(t *testing.T) {
	for _, s := range []string{"618 123 4567", "+52 (618) 123-4567"} {
		n, e := normalizePhone(s)
		if e != nil || n != "+526181234567" {
			t.Fatal(n, e)
		}
	}
	for _, s := range []string{"", "abc", "123", "+52123"} {
		if _, e := normalizePhone(s); e == nil {
			t.Fatal(s)
		}
	}
}
