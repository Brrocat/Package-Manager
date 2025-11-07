package ssh

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type SSHDownloader struct {
	client *SSHClient
}

func NewSSHDownloader(client *SSHClient) *SSHDownloader {
	return &SSHDownloader{client: client}
}

func (sd *SSHDownloader) DownloadFile(remotePath, localPath string) error {
	sftpClient, err := sd.client.GetSFTPClient()
	if err != nil {
		return fmt.Errorf("failed to get SFTP client: %v", err)
	}
	defer sftpClient.Close()

	remoteFile, err := sftpClient.Open(remotePath)
	if err != nil {
		return fmt.Errorf("failed to open remote file: %v", err)
	}
	defer remoteFile.Close()

	if err := os.MkdirAll(filepath.Dir(localPath), 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %v", err)
	}

	localFile, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("failed to create local file: %v", err)
	}
	defer localFile.Close()

	if _, err := io.Copy(localFile, remoteFile); err != nil {
		return fmt.Errorf("failed to copy remote file: %v", err)
	}

	return nil
}

func (sd *SSHDownloader) ListFiles(remotePath string) ([]string, error) {
	sftpClient, err := sd.client.GetSFTPClient()
	if err != nil {
		return nil, fmt.Errorf("failed to get SFTP client: %w", err)
	}
	defer sftpClient.Close()

	files, err := sftpClient.ReadDir(remotePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read remote directory: %w", err)
	}

	var fileNames []string
	for _, file := range files {
		if !file.IsDir() {
			fileNames = append(fileNames, file.Name())
		}
	}

	return fileNames, nil
}
