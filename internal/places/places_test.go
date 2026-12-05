package places

import "testing"

func TestCity(t *testing.T) {
	tests := []struct {
		state, name, want string
		ok                bool
	}{
		{state: "RJ", name: "Nova Friburgo", want: "Nova Friburgo", ok: true},
		{state: "SP", name: "  sao   paulo ", want: "São Paulo", ok: true},
		{state: "SP", name: "embu guacu", want: "Embu-Guaçu", ok: true},
		{state: "SP", name: "Santa Barbara D Oeste", want: "Santa Bárbara d'Oeste", ok: true},
		{state: "PE", name: "Abreu e Lima", want: "Abreu e Lima", ok: true},
		{state: "PA", name: "13313"},
		{state: "PA", name: "Nova Friburgo"},
		{state: "XX", name: "Belém"},
		{state: "PA", name: ""},
	}

	for _, test := range tests {
		got, ok := City(test.state, test.name)
		if got != test.want || ok != test.ok {
			t.Errorf("City(%q, %q) = %q, %v; want %q, %v", test.state, test.name, got, ok, test.want, test.ok)
		}
	}
}

func TestValidState(t *testing.T) {
	for state, want := range map[string]bool{"RJ": true, "DF": true, "TO": true, "XX": false, "rj": false, "": false} {
		if got := ValidState(state); got != want {
			t.Errorf("ValidState(%q) = %v, want %v", state, got, want)
		}
	}
}

func TestCEPInState(t *testing.T) {
	tests := []struct {
		cep, state string
		valid, in  bool
	}{
		{cep: "28625548", state: "RJ", valid: true, in: true},
		{cep: "66010000", state: "PA", valid: true, in: true},
		{cep: "01001000", state: "SP", valid: true, in: true},
		{cep: "81381381", state: "PA", valid: true},
		{cep: "36958043", state: "PE", valid: true},
		{cep: "11111111", state: "SP"},
		{cep: "2862554", state: "RJ"},
		{cep: "2862554a", state: "RJ"},
		{cep: "", state: "RJ"},
	}

	for _, test := range tests {
		if got := ValidCEP(test.cep); got != test.valid {
			t.Errorf("ValidCEP(%q) = %v, want %v", test.cep, got, test.valid)
		}
		if got := CEPInState(test.cep, test.state); got != test.in {
			t.Errorf("CEPInState(%q, %q) = %v, want %v", test.cep, test.state, got, test.in)
		}
	}
}
