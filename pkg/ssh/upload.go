package ssh

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type SSHUploader struct {
	client *SSHClient
}

func NewSSHUploader(client *SSHClient) *SSHUploader {
	return &SSHUploader{client: client}
}

func (su *SSHUploader) UploadFile(localPath, remotePath string) error {
	sftpClient, err := su.client.GetSFTPClient()
	if err != nil {
		return fmt.Errorf("failed to get SFTP client: %w", err)
	}
	defer sftpClient.Close()

	// Создаём удалённый каталог, если его нет
	remoteDir := filepath.Dir(remotePath)
	if err := sftpClient.MkdirAll(remoteDir); err != nil {
		return fmt.Errorf("failed to create remote directory: %w", err)
	}

	localFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("failed to open local file: %w", err)
	}
	defer localFile.Close()

	remoteFile, err := sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("failed to create remote file: %w", err)
	}
	defer remoteFile.Close()

	if _, err := io.Copy(remoteFile, localFile); err != nil {
		return fmt.Errorf("failed to copy file content: %w", err)
	}

	return nil
}
