package geoip

import (
	"path/filepath"
)

func filepathBase(p string) string {
	return filepath.Base(p)
}

// firstEnglishName returns the English name if present, else any name.
func firstEnglishName(names map[string]string) string {
	if names == nil {
		return ""
	}

	if en, ok := names["en"]; ok && en != "" {
		return en
	}

	for _, v := range names {
		if v != "" {
			return v
		}
	}

	return ""
}
