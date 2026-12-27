package i18n

import (
	"os"
	"path/filepath"
	"testing"
)

// The languages of the application: German and Swedish can be chosen while their texts are not
// complete; a missing text is shown in English, and every letter case of a code is the language
func TestLanguages(t *testing.T) {
	ts := GetInstance()
	if got := ts.CanonicalLanguage("DE-DE"); got != "de-DE" {
		t.Errorf("CanonicalLanguage(DE-DE) = %q", got)
	}
	if got := ts.CanonicalLanguage("sv-se"); got != "sv-SE" {
		t.Errorf("CanonicalLanguage(sv-se) = %q", got)
	}
	if got := ts.CanonicalLanguage("fr-FR"); got != "en-US" {
		t.Errorf("CanonicalLanguage(fr-FR) = %q, want the default", got)
	}
	for _, code := range []string{"en-US", "nb-NO", "da-DK"} {
		if !LanguageComplete(code) {
			t.Errorf("%s is not complete", code)
		}
	}
	for _, code := range []string{"de-DE", "sv-SE"} {
		if LanguageComplete(code) {
			t.Errorf("%s is complete before its texts are", code)
		}
		_, ok := LookupLanguage(code)
		if !ok {
			t.Errorf("%s is not a language", code)
		}
	}
	if LanguageComplete("fr-FR") {
		t.Error("fr-FR is complete")
	}
	// a text the language does not have (yet): English
	dir := t.TempDir()
	for lang, text := range map[string]string{
		"en-US": "messages:\n  ONLY_IN_ENGLISH: \"Only in English\"\n",
		"sv-SE": "messages:\n  BOTH: \"Båda\"\n",
	} {
		err := os.MkdirAll(filepath.Join(dir, lang), 0o755)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, lang, "messages.yaml"), []byte(text), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	fallback := &TranslationService{translations: make(map[string]map[string]string), defaultLang: "en-US"}
	if err := fallback.LoadDir(dir); err != nil {
		t.Fatal(err)
	}
	if got := fallback.Message("ONLY_IN_ENGLISH", "sv-SE"); got != "Only in English" {
		t.Errorf("sv-SE text %q, want the English %q", got, "Only in English")
	}
	// the supported languages are the application's, in the picker's order
	codes := ts.GetSupportedLanguages()
	if len(codes) != len(languages) || codes[0] != "en-US" {
		t.Errorf("supported languages %v", codes)
	}
	// every language of the application has a translations folder only when it has texts; a
	// complete language has one
	for _, code := range CompleteLanguages() {
		ts.mu.RLock()
		_, ok := ts.translations[code]
		ts.mu.RUnlock()
		if !ok {
			t.Errorf("complete language %s has no texts", code)
		}
	}
}

// The language picker marks the languages whose texts are not complete
func TestPickerName(t *testing.T) {
	if got := (Language{Name: "Dansk", Complete: true}).PickerName(); got != "Dansk" {
		t.Errorf("complete: %q", got)
	}
	if got := (Language{Name: "Deutsch"}).PickerName(); got != "Deutsch (beta)" {
		t.Errorf("not complete: %q", got)
	}
}

// Apps must bring their texts in en-US, nb-NO and da-DK; German and Swedish are optional, also
// once their base texts are complete
func TestAppLanguages(t *testing.T) {
	got := AppLanguages()
	want := []string{"en-US", "da-DK", "nb-NO"}
	if len(got) != len(want) {
		t.Fatalf("app languages %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("app languages %v, want %v", got, want)
		}
	}
	for _, code := range []string{"de-DE", "SV-SE", "fr-FR"} {
		if AppTextsRequired(code) {
			t.Errorf("%s: app texts required", code)
		}
	}
	if !AppTextsRequired("NB-NO") {
		t.Error("NB-NO: app texts not required")
	}
}
