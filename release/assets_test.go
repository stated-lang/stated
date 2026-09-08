package release

import "testing"

func TestLanguagePackage(t *testing.T) {
	vocabulary, profile, err := LanguagePackage()
	if err != nil {
		t.Fatal(err)
	}
	if vocabulary.ID == "" || profile.ID == "" || len(vocabulary.Sources) != len(vocabulary.Definitions) {
		t.Fatalf("incomplete installed package: %q %q %d/%d", vocabulary.ID, profile.ID, len(vocabulary.Sources), len(vocabulary.Definitions))
	}
}
