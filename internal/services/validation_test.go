package services

import (
	"strings"
	"testing"

	"github.com/kauanpecanha/odsquiz-initiatives/internal/apperrors"
	"github.com/kauanpecanha/odsquiz-initiatives/internal/models"
)

func TestNormalizeFieldsOnCreate(t *testing.T) {
	tests := []struct {
		name   string
		change func(one *models.Initiative)
		code   apperrors.Code
	}{
		{"valid", func(*models.Initiative) {}, ""},
		{"blank name", func(one *models.Initiative) { one.Name = "  " }, apperrors.CodeInvalidName},
		{"numeric name", func(one *models.Initiative) { one.Name = "13313" }, apperrors.CodeInvalidName},
		{"name with digits", func(one *models.Initiative) { one.Name = "Projeto 21" }, ""},
		{"long name", func(one *models.Initiative) { one.Name = strings.Repeat("a", maxNameLength+1) }, apperrors.CodeInvalidName},
		{"control character", func(one *models.Initiative) { one.Name = "Horta\x00Viva" }, apperrors.CodeInvalidName},
		{"unknown type", func(one *models.Initiative) { one.Type = "ONG" }, apperrors.CodeInvalidType},
		{"numeric acting area", func(one *models.Initiative) { one.ActingArea = "123" }, apperrors.CodeInvalidActingArea},
		{"negative impact", func(one *models.Initiative) { one.Impact = -1 }, apperrors.CodeInvalidImpact},
		{"huge impact", func(one *models.Initiative) { one.Impact = maxImpact + 1 }, apperrors.CodeInvalidImpact},
		{"zero ods", func(one *models.Initiative) { one.MainODS = 0 }, apperrors.CodeInvalidMainODS},
		{"ods 18", func(one *models.Initiative) { one.MainODS = 18 }, ""},
		{"ods 19", func(one *models.Initiative) { one.MainODS = 19 }, apperrors.CodeInvalidMainODS},
		{"invalid email", func(one *models.Initiative) { one.EmailOwner = "contato@horta" }, apperrors.CodeInvalidEmail},
		{"numeric address", func(one *models.Initiative) { one.Address = "10" }, apperrors.CodeInvalidAddress},
		{"unknown state", func(one *models.Initiative) { one.State = "XX" }, apperrors.CodeInvalidState},
		{"numeric city", func(one *models.Initiative) { one.City = "13313" }, apperrors.CodeInvalidCity},
		{"short cep", func(one *models.Initiative) { one.CEP = "2862554" }, apperrors.CodeInvalidCEP},
		{"cep from another state", func(one *models.Initiative) { one.CEP = "81381381" }, apperrors.CodeCEPStateMismatch},
		{"point outside brazil", func(one *models.Initiative) { one.Lat, one.Lon = 0, 0 }, apperrors.CodeInvalidLocation},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			one := validInitiative()
			test.change(one)
			assertCode(t, normalizeFields(one, requiredColumns), test.code)
		})
	}
}

func TestNormalizeFieldsStoresOfficialValues(t *testing.T) {
	one := validInitiative()
	one.Name = "  Horta   Viva "
	one.EmailOwner = " Contato@HortaViva.org.br "
	one.CEP = "28625-548"
	one.City = "nova friburgo"
	one.State = "rj"

	if err := normalizeFields(one, requiredColumns); err != nil {
		t.Fatal(err)
	}

	if one.Name != "Horta Viva" || one.EmailOwner != "contato@hortaviva.org.br" ||
		one.CEP != "28625548" || one.City != "Nova Friburgo" || one.State != "RJ" {
		t.Fatalf("got %q %q %q %q %q", one.Name, one.EmailOwner, one.CEP, one.City, one.State)
	}
}

func TestNormalizeFieldsChecksOnlySentColumns(t *testing.T) {
	one := &models.Initiative{Name: "Horta Viva"}
	if err := normalizeFields(one, []string{"name"}); err != nil {
		t.Fatalf("name only: %v", err)
	}

	one = &models.Initiative{CEP: "28625548"}
	assertCode(t, normalizeFields(one, []string{"cep"}), apperrors.CodeInvalidState)
}
