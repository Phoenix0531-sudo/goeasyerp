package i18n

import "strings"

// Language is a language of the application: its code (the folder of its texts,
// translations/<code>), its name in the language itself, whether its texts are complete, and
// whether every app must bring its texts in it. A language whose texts are not complete yet can
// be chosen; a text it does not have yet is shown in the default language (English). The checks
// that every text of the base exists in every language cover the complete languages only.
type Language struct {
	Code     string
	Name     string
	Complete bool
	// AppTexts: every app must bring its texts in this language (extmerge --check-texts). In a
	// language without it an app's texts are optional: a text the app does not have is shown
	// in the default language (English). Kept apart from Complete, so a language whose base
	// texts become complete does not break the apps written before it.
	AppTexts bool
}

// languages: every language of the application, in the order of the language picker. A new
// language is added here (not complete), then its texts; it becomes complete when all its
// texts are there.
var languages = []Language{
	{Code: "en-US", Name: "English (US)", Complete: true, AppTexts: true},
	{Code: "da-DK", Name: "Dansk", Complete: true, AppTexts: true},
	{Code: "nb-NO", Name: "Norsk (Bokmål)", Complete: true, AppTexts: true},
	{Code: "de-DE", Name: "Deutsch", Complete: false},
	{Code: "sv-SE", Name: "Svenska", Complete: false},
}

// PickerName is the language's name in the language picker: its name, marked "(beta)" while
// its texts are not complete
func (l Language) PickerName() string {
	if l.Complete {
		return l.Name
	}
	return l.Name + " (beta)"
}

// Languages returns the languages of the application, in the order of the language picker
func Languages() []Language {
	return append([]Language(nil), languages...)
}

// LanguageCodes returns the codes of every language of the application
func LanguageCodes() []string {
	codes := make([]string, 0, len(languages))
	for _, l := range languages {
		codes = append(codes, l.Code)
	}
	return codes
}

// CompleteLanguages returns the codes of the languages whose texts are complete: every text
// must exist in each of them
func CompleteLanguages() []string {
	var codes []string
	for _, l := range languages {
		if l.Complete {
			codes = append(codes, l.Code)
		}
	}
	return codes
}

// LookupLanguage returns the language with the code in any letter case ("DE-DE" → de-DE)
func LookupLanguage(code string) (Language, bool) {
	for _, l := range languages {
		if strings.EqualFold(l.Code, code) {
			return l, true
		}
	}
	return Language{}, false
}

// LanguageComplete reports whether the language's texts are complete (false for a language the
// application does not have)
func LanguageComplete(code string) bool {
	l, ok := LookupLanguage(code)
	return ok && l.Complete
}

// AppTextsRequired reports whether every app must bring its texts in the language (false for a
// language the application does not have)
func AppTextsRequired(code string) bool {
	l, ok := LookupLanguage(code)
	return ok && l.AppTexts
}

// AppLanguages returns the codes of the languages every app must bring its texts in
func AppLanguages() []string {
	var codes []string
	for _, l := range languages {
		if l.AppTexts {
			codes = append(codes, l.Code)
		}
	}
	return codes
}
