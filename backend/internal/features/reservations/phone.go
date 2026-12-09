package reservations

import (
	"errors"
	"regexp"
	"strings"
)

var internationalPhone = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
var mexicanPhone = regexp.MustCompile(`^[0-9]{10}$`)
var ErrPhone = errors.New("Escribe un teléfono mexicano de 10 dígitos o incluye el prefijo internacional con +.")

func normalizePhone(input string) (string, error) {
	number := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(input))
	if mexicanPhone.MatchString(number) {
		return "+52" + number, nil
	}
	if internationalPhone.MatchString(number) && (!strings.HasPrefix(number, "+52") || len(number) == 13) {
		return number, nil
	}
	return "", ErrPhone
}
