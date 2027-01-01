package model

import "testing"

func TestDefaultConfigDoesNotShipToken(t *testing.T) {
	if token := NewDefaultFileConfig().Token; token != "" {
		t.Fatalf("default token must be empty, got %q", token)
	}
}

func TestClearLegacyDefaultTokenKeepsPersonalCredential(t *testing.T) {
	config := &FileConfig{Token: "personal-token"}
	if config.ClearLegacyDefaultToken() || config.Token != "personal-token" {
		t.Fatal("personal token must remain unchanged")
	}
}

func TestLegacyOutOfRangeShowModeNormalizesCleanly(t *testing.T) {
	config := &FileConfig{ShowMode: 3}
	if got := config.GetShowModeText(); got == "" {
		t.Fatal("legacy out-of-range show_mode must resolve to a non-empty label")
	}
	next := config.SwitchShowMode()
	if next != 1 {
		t.Fatalf("switching from normalized ShowModeAll should advance to 1, got %d", next)
	}
}
