package archive

import (
	"Package-Manager/pkg/types"
	"os"
	"path/filepath"
)

type FileCollector struct{}

func NewFileCollector() *FileCollector {
	return &FileCollector{}
}

func (fc *FileCollector) CollectFiles(targets []types.Target) ([]string, error) {
	var allFiles []string
	seenFiles := make(map[string]bool)

	for _, target := range targets {
		files, err := fc.collectFromTarget(target)
		if err != nil {
			return nil, err
		}

		for _, file := range files {
			if !seenFiles[file] {
				seenFiles[file] = true
				allFiles = append(allFiles, file)
			}
		}
	}

	return allFiles, nil
}

func (fc *FileCollector) collectFromTarget(target types.Target) ([]string, error) {
	baseDir := filepath.Dir(target.Path)
	pattern := filepath.Base(target.Path)

	var files []string

	err := filepath.Walk(baseDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		// Проверяем файл на соответствие шаблону
		matched, err := filepath.Match(pattern, filepath.Base(path))
		if err != nil {
			return err
		}

		if matched {
			// Исключение шаблона
			if target.Exclude != "" {
				excludeMatch, err := filepath.Match(target.Exclude, filepath.Base(path))
				if err != nil {
					return err
				}
				if excludeMatch {
					return nil
				}
			}
			files = append(files, path)
		}

		return nil
	})

	return files, err
}
