package xspf

import (
	"path/filepath"
	"strings"
)

const NoCommonPathMessage = "Не удалось определить общий путь"

func FindCommonPath(paths []string) string {
	if len(paths) == 0 {
		return NoCommonPathMessage
	}

	commonPath := filepath.Dir(paths[0])
	for _, path := range paths[1:] {
		for commonPath != "" && !strings.HasPrefix(path, commonPath) {
			commonPath = filepath.Dir(commonPath)
		}
		if commonPath == "" || commonPath == "/" {
			return NoCommonPathMessage
		}
	}

	return commonPath
}
