// Package release provides the installed, versioned language package used by
// the project-authoring compiler command.
package release

import (
	"embed"
	"fmt"

	"github.com/stated-lang/stated/engineering"
)

//go:embed library/vocabulary.json library/profile.json library/definitions/*.txt
var files embed.FS

const Revision = "stated-authoring-v0.2-experiment-1"

// LanguagePackage returns fresh decoded metadata and source-defined library
// bodies. The package is embedded in the compiler binary and does not depend on
// a working tree at authoring or build time.
func LanguagePackage() (engineering.Vocabulary, engineering.Profile, error) {
	var vocabulary engineering.Vocabulary
	var profile engineering.Profile
	vocabularyBytes, err := files.ReadFile("library/vocabulary.json")
	if err != nil {
		return vocabulary, profile, err
	}
	profileBytes, err := files.ReadFile("library/profile.json")
	if err != nil {
		return vocabulary, profile, err
	}
	if err := engineering.Decode(vocabularyBytes, &vocabulary); err != nil {
		return vocabulary, profile, fmt.Errorf("installed vocabulary: %w", err)
	}
	if err := engineering.Decode(profileBytes, &profile); err != nil {
		return vocabulary, profile, fmt.Errorf("installed profile: %w", err)
	}
	vocabulary.Sources = make(map[string]string, len(vocabulary.Definitions))
	for _, definition := range vocabulary.Definitions {
		body, err := files.ReadFile("library/" + definition.BodyFile)
		if err != nil {
			return vocabulary, profile, fmt.Errorf("installed definition %s: %w", definition.ID, err)
		}
		vocabulary.Sources[definition.BodyFile] = string(body)
	}
	return vocabulary, profile, nil
}
