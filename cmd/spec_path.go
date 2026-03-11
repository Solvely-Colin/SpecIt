package cmd

import "path/filepath"

func projectRootFromSpecPath(specPath string) (string, error) {
	absPath, err := filepath.Abs(specPath)
	if err != nil {
		return "", err
	}
	return filepath.Dir(absPath), nil
}
