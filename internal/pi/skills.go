package pi

import (
	"path/filepath"
	"slices"
)

// Skills returns the names of the skills in the folder dir. Each is a folder with a
// file SKILL.md. They can be in other folders, as in a collection of skills.
func Skills(dir string) ([]string, error) {
	var names []string
	for _, pattern := range []string{"*", "*/*", "*/*/*"} {
		files, err := filepath.Glob(filepath.Join(dir, pattern, "SKILL.md"))
		if err != nil {
			return nil, err
		}
		for _, file := range files {
			names = append(names, filepath.Base(filepath.Dir(file)))
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}
