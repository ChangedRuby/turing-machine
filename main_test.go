package main

import "testing"

func TestCasos(t *testing.T) {
	casos := []struct {
		entrada string
		aceita  bool
	}{
		{"111X11=111111", true},
		{"111X11=11111", false},
		{"111X11=1111111", false},
		{"X111=", true},
		{"111X=", true},
		{"11X11X11=1111", false},
	}
	for _, c := range casos {
		aceitou, _ := executar(limpar(c.entrada), false)
		if aceitou != c.aceita {
			t.Errorf("%q: aceitou = %v, esperado %v", c.entrada, aceitou, c.aceita)
		}
	}
}
