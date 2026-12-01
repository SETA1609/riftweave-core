package characters

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Profile is the current character of a single player (BE_S25_04, common.json "profile",
// docs/backend/files.md#the-profile): the id of a saved character, not a copy of it.
type Profile struct {
	CharacterID string `json:"character_id"`
	SelectedAt  string `json:"selected_at"`
}

// ErrNoProfile is reading the profile when no character is selected.
var ErrNoProfile = errors.New("no profile: select a character with riftweave characters select <id>")

// profileFile is the profile's file, beside the character list's directory.
const profileFile = "profile.json"

func (library Library) profilePath() string {
	return filepath.Join(filepath.Dir(library.Directory), profileFile)
}

// Select makes the saved character with this id the profile.
func (library Library) Select(id string) (Profile, error) {
	if _, err := library.Open(id); err != nil {
		return Profile{}, err
	}
	var profile Profile = Profile{CharacterID: id, SelectedAt: library.now()}
	content, err := json.Marshal(profile)
	if err != nil {
		return Profile{}, err
	}
	if err := os.MkdirAll(filepath.Dir(library.profilePath()), 0o755); err != nil {
		return Profile{}, err
	}
	return profile, writeAtomically(library.profilePath(), append(content, '\n'))
}

// Current is the profile and its saved character. A profile whose character is gone is cleared,
// so it never names a character the list does not hold.
func (library Library) Current() (Profile, Saved, error) {
	content, err := os.ReadFile(library.profilePath())
	if errors.Is(err, fs.ErrNotExist) {
		return Profile{}, Saved{}, ErrNoProfile
	} else if err != nil {
		return Profile{}, Saved{}, err
	}
	var profile Profile
	if err := json.Unmarshal(content, &profile); err != nil {
		return Profile{}, Saved{}, fmt.Errorf("%s: %v", library.profilePath(), err)
	}
	saved, err := library.Open(profile.CharacterID)
	if errors.Is(err, ErrNotFound) {
		return Profile{}, Saved{}, errors.Join(ErrNoProfile, library.Unselect())
	} else if err != nil {
		return Profile{}, Saved{}, err
	}
	return profile, saved, nil
}

// Unselect clears the profile; with none selected it does nothing.
func (library Library) Unselect() error {
	if err := os.Remove(library.profilePath()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// selects reports whether the profile names this character.
func (library Library) selects(id string) bool {
	content, err := os.ReadFile(library.profilePath())
	if err != nil {
		return false
	}
	var profile Profile
	return json.Unmarshal(content, &profile) == nil && profile.CharacterID == id
}
