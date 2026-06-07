package service

import "testing"

func TestNormalizeHeader(t *testing.T) {
	got := normalizeHeader("Descrição Conta")
	if got != "DESCRICAOCONTA" {
		t.Fatalf("normalizeHeader() = %q", got)
	}
}

func TestFormatFieldStrictNumeric(t *testing.T) {
	got := formatFieldStrict("12.0", "NUMÉRICO", 5)
	if got != "00012" {
		t.Fatalf("formatFieldStrict() = %q", got)
	}
}

func TestCleanCurrencyGeneral(t *testing.T) {
	got := cleanCurrencyGeneral("R$ 1.234,56")
	if got != 1234.56 {
		t.Fatalf("cleanCurrencyGeneral() = %v", got)
	}
}

func TestParseAccountLine(t *testing.T) {
	ana, red, desc := parseAccountLine("1.2.3 Caixa (45)")
	if ana != "1.2.3" || red != "45" || desc != "Caixa" {
		t.Fatalf("parseAccountLine() = %q, %q, %q", ana, red, desc)
	}
}
