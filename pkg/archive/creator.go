package archive

import (
	"Package-Manager/pkg/types"
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type ArchiveCreator struct{}

func NewArchiveCreator() *ArchiveCreator {
	return &ArchiveCreator{}
}

func (ac *ArchiveCreator) CreateArchive(files []string, config *types.PacketConfig, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create archive file: %v", err)
	}
	defer file.Close()

	gzipWriter := gzip.NewWriter(file)
	defer gzipWriter.Close()

	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	// Добавление файла метаданных
	metadata := fmt.Sprintf("name: %s\nversion: %s\n", config.Name, config.Ver)
	if err := ac.addBytesToTar(tarWriter, "metadata.txt", []byte(metadata)); err != nil {
		return err
	}

	// Добавление всех собранных данных
	for _, filePath := range files {
		if err := ac.addFileToTar(tarWriter, filePath); err != nil {
			return fmt.Errorf("failed to add file %s to archive: %v", filePath, err)
		}
	}

	return nil
}

func (ac *ArchiveCreator) addFileToTar(tarWriter *tar.Writer, filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return err
	}

	header := &tar.Header{
		Name:    filepath.Base(filePath),
		Size:    stat.Size(),
		Mode:    int64(stat.Mode()),
		ModTime: stat.ModTime(),
	}

	if err := tarWriter.WriteHeader(header); err != nil {
		return err
	}

	if _, err := io.Copy(tarWriter, file); err != nil {
		return err
	}

	return nil
}

func (ac *ArchiveCreator) addBytesToTar(tarWriter *tar.Writer, filename string, data []byte) error {
	header := &tar.Header{
		Name: filename,
		Size: int64(len(data)),
		Mode: 0644,
	}

	if err := tarWriter.WriteHeader(header); err != nil {
		return err
	}

	if _, err := tarWriter.Write(data); err != nil {
		return err
	}

	return nil
}
