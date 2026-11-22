package unbound

import (
	"testing"

	"github.com/browningluke/opnsense-go/pkg/unbound"
)

func TestConvertSettingsSafeSearchBothShapes(t *testing.T) {
	// 26.7+: safesearch lives under general.
	newShape := &unbound.SettingsMonad{}
	newShape.Unbound.General.SafeSearch = "1"
	model, err := convertSettingsStructToSchema(newShape)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.DNSBL.ForceSafeSearch.ValueBool() {
		t.Errorf("expected force_safe_search from general.safesearch")
	}

	// Older releases: only the dnsbl key is returned.
	oldShape := &unbound.SettingsMonad{}
	oldShape.Unbound.DNSBL.SafeSearch = "1"
	model, err = convertSettingsStructToSchema(oldShape)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.DNSBL.ForceSafeSearch.ValueBool() {
		t.Errorf("expected force_safe_search from dnsbl.safesearch")
	}

	// Writes set both keys.
	out, err := convertSettingsSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.General.SafeSearch != "1" || out.DNSBL.SafeSearch != "1" {
		t.Errorf("expected both safesearch keys set, got general %q dnsbl %q", out.General.SafeSearch, out.DNSBL.SafeSearch)
	}
}

func TestConvertSettingsStatsBelowNxDomain(t *testing.T) {
	in := &unbound.SettingsMonad{}
	in.Unbound.General.Stats = "1"
	in.Unbound.Advanced.BelowNxDomain = "0"
	model, err := convertSettingsStructToSchema(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !model.General.EnableStatistics.ValueBool() || model.Advanced.BelowNxDomain.ValueBool() {
		t.Errorf("unexpected model: stats %v below_nxdomain %v", model.General.EnableStatistics, model.Advanced.BelowNxDomain)
	}
	out, err := convertSettingsSchemaToStruct(model)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.General.Stats != "1" || out.Advanced.BelowNxDomain != "0" {
		t.Errorf("round trip mismatch: stats %q belownxdomain %q", out.General.Stats, out.Advanced.BelowNxDomain)
	}

	// Empty belownxdomain falls back to the model default (true).
	def, _ := convertSettingsStructToSchema(&unbound.SettingsMonad{})
	if !def.Advanced.BelowNxDomain.ValueBool() {
		t.Errorf("expected below_nxdomain default true")
	}
}
