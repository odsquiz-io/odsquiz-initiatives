package services

import (
	"net/mail"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/places"
)

const (
	maxNameLength       = 120
	maxActingAreaLength = 120
	maxAddressLength    = 255
	maxEmailLength      = 254
	maxImpact           = 10_000_000
)

// requiredColumns are the fields every new initiative must fill in.
var requiredColumns = []string{
	"name", "type", "acting_area", "impact", "main_ods", "email_owner", "address", "cep", "city", "state", "lat", "lon",
}

// initiativeTypes are the organization types offered by the form.
var initiativeTypes = []string{"Sociedade Civil", "Instituição Pública", "Instituição Privada"}

// normalizeFields validates and normalizes the given columns; a create passes every updatable column.
// CEP, city and state are checked together, and so are latitude and longitude.
func normalizeFields(one *models.Initiative, columns []string) error {
	sent := func(names ...string) bool {
		return slices.ContainsFunc(names, func(name string) bool { return slices.Contains(columns, name) })
	}

	texts := []struct {
		column    string
		value     *string
		maxLength int
		invalid   apperrors.Code
	}{
		{"name", &one.Name, maxNameLength, apperrors.CodeInvalidName},
		{"acting_area", &one.ActingArea, maxActingAreaLength, apperrors.CodeInvalidActingArea},
		{"address", &one.Address, maxAddressLength, apperrors.CodeInvalidAddress},
	}
	for _, text := range texts {
		if !sent(text.column) {
			continue
		}
		value, ok := normalizeText(*text.value, text.maxLength)
		if !ok {
			return apperrors.BadRequest(text.invalid, nil)
		}
		*text.value = value
	}

	if sent("type") {
		one.Type = strings.TrimSpace(one.Type)
		if !slices.Contains(initiativeTypes, one.Type) {
			return apperrors.BadRequest(apperrors.CodeInvalidType, nil)
		}
	}

	if sent("impact") && (one.Impact < 0 || one.Impact > maxImpact) {
		return apperrors.BadRequest(apperrors.CodeInvalidImpact, nil)
	}

	if sent("main_ods") && (one.MainODS < 1 || one.MainODS > 17) {
		return apperrors.BadRequest(apperrors.CodeInvalidMainODS, nil)
	}

	if sent("email_owner") {
		email, ok := normalizeEmail(one.EmailOwner)
		if !ok {
			return apperrors.BadRequest(apperrors.CodeInvalidEmail, nil)
		}
		one.EmailOwner = email
	}

	if sent("cep", "city", "state") {
		if err := normalizeLocation(one); err != nil {
			return err
		}
	}

	if sent("lat", "lon") && !inBrazil(one.Lat, one.Lon) {
		return apperrors.BadRequest(apperrors.CodeInvalidLocation, nil)
	}

	return nil
}

// normalizeText collapses spaces and accepts 2 to maxLength characters with at least one letter
// and no control characters.
func normalizeText(value string, maxLength int) (string, bool) {
	value = strings.Join(strings.Fields(value), " ")
	length := utf8.RuneCountInString(value)

	return value, length >= 2 && length <= maxLength &&
		strings.IndexFunc(value, unicode.IsLetter) >= 0 &&
		strings.IndexFunc(value, unicode.IsControl) == -1
}

// normalizeEmail lowercases the address and accepts a bare RFC 5322 address with a dotted domain.
func normalizeEmail(email string) (string, bool) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > maxEmailLength {
		return "", false
	}

	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return "", false
	}

	domain := email[strings.LastIndex(email, "@")+1:]
	return email, strings.Contains(strings.Trim(domain, "."), ".")
}

// normalizeLocation keeps the CEP digits, uppercases the UF and replaces the city with its official
// IBGE name.
func normalizeLocation(one *models.Initiative) error {
	one.CEP = strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, one.CEP)
	one.State = strings.ToUpper(strings.TrimSpace(one.State))

	if !places.ValidState(one.State) {
		return apperrors.BadRequest(apperrors.CodeInvalidState, nil)
	}

	city, ok := places.City(one.State, one.City)
	if !ok {
		return apperrors.BadRequest(apperrors.CodeInvalidCity, nil)
	}
	one.City = city

	if !places.ValidCEP(one.CEP) {
		return apperrors.BadRequest(apperrors.CodeInvalidCEP, nil)
	}

	if !places.CEPInState(one.CEP, one.State) {
		return apperrors.BadRequest(apperrors.CodeCEPStateMismatch, nil)
	}

	return nil
}

// inBrazil reports whether the point lies in a box around Brazil, oceanic islands included.
func inBrazil(lat, lon float64) bool {
	return lat >= -34 && lat <= 6 && lon >= -74.5 && lon <= -28.5
}
