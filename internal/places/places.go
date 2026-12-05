// Package places checks Brazilian states, municipalities and CEPs against official reference data.
package places

import (
	_ "embed"
	"encoding/json"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// Municipalities of each UF from the IBGE localities API
// (servicodados.ibge.gov.br/api/v1/localidades/municipios), retrieved on 2026-12-04.
//
//go:embed municipalities.json
var municipalitiesJSON []byte

// cities maps each UF to its municipalities, keyed by folded name.
var cities = func() map[string]map[string]string {
	var byState map[string][]string
	if err := json.Unmarshal(municipalitiesJSON, &byState); err != nil {
		panic(err)
	}

	cities := make(map[string]map[string]string, len(byState))
	for state, names := range byState {
		cities[state] = make(map[string]string, len(names))
		for _, name := range names {
			cities[state][fold(name)] = name
		}
	}

	return cities
}()

// The first CEP digit is the postal zone, and each zone covers whole states.
var zoneStates = map[byte]string{
	'0': "SP", '1': "SP", '2': "RJ ES", '3': "MG", '4': "BA SE",
	'5': "PE AL PB RN", '6': "CE PI MA PA AP AM RR AC", '7': "DF GO TO MT RO MS",
	'8': "PR SC", '9': "RS",
}

// ValidState reports whether state is one of the 27 UF abbreviations.
func ValidState(state string) bool {
	_, ok := cities[state]
	return ok
}

// City returns the official name of a municipality of the state, ignoring case, accents,
// hyphens and apostrophes; ok is false when the state has no such municipality.
func City(state, name string) (string, bool) {
	official, ok := cities[state][fold(name)]
	return official, ok
}

// ValidCEP reports whether cep has 8 digits that are not all the same.
func ValidCEP(cep string) bool {
	if len(cep) != 8 || strings.Count(cep, cep[:1]) == len(cep) {
		return false
	}

	return strings.IndexFunc(cep, func(r rune) bool { return r < '0' || r > '9' }) == -1
}

// CEPInState reports whether the CEP's postal zone covers the state.
func CEPInState(cep, state string) bool {
	return ValidCEP(cep) && ValidState(state) && strings.Contains(zoneStates[cep[0]], state)
}

func fold(name string) string {
	// A new chain per call: transformers keep state and are not safe for concurrent use.
	stripMarks := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)))
	folded, _, err := transform.String(stripMarks, strings.ToLower(name))
	if err != nil {
		folded = strings.ToLower(name)
	}

	folded = strings.Map(func(r rune) rune {
		if strings.ContainsRune("-'’`´.,", r) {
			return ' '
		}
		return r
	}, folded)

	return strings.Join(strings.Fields(folded), " ")
}
