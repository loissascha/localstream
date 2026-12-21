package app

import "testing"

func TestNewServerAddressValidation(t *testing.T) {
	a := " http://127.0.0.1:1234/ "
	err := validateNewServerAddress(a)
	if err != nil {
		t.Error("unexpected validation error", err.Error())
	}

	a = " https://127.0.0.1:1234/ "
	err = validateNewServerAddress(a)
	if err != nil {
		t.Error("unexpected validation error", err.Error())
	}
}
