package ssh

import (
	"fmt"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"net"
	"os"
	"time"
)

type SSHConfig struct {
	Host     string
	Port     string
	Username string
	Password string
	KeyFile  string
}

type SSHClient struct {
	config *SSHConfig
	client *ssh.Client
}

func NewSSHClient(config *SSHConfig) *SSHClient {
	if config.Port == "" {
		config.Port = "22"
	}
	return &SSHClient{
		config: config}
}

func (s *SSHClient) Connect() error {
	var authMethods []ssh.AuthMethod

	if s.config.Password != "" {
		authMethods = append(authMethods, ssh.Password(s.config.Password))
	}

	if s.config.KeyFile != "" {
		key, err := os.ReadFile(s.config.KeyFile)
		if err != nil {
			return fmt.Errorf("failed to read key file: %v", err)
		}

		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return fmt.Errorf("failed to parse private key: %v", err)
		}

		authMethods = append(authMethods, ssh.PublicKeys(signer))
	}

	if len(authMethods) == 0 {
		return fmt.Errorf("no authentication methods provided")
	}

	sshConfig := &ssh.ClientConfig{
		User:            s.config.Username,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         30 * time.Second,
	}

	client, err := ssh.Dial("tcp", net.JoinHostPort(s.config.Host, s.config.Port), sshConfig)
	if err != nil {
		return fmt.Errorf("failed to dial: %v", err)
	}

	s.client = client
	return nil
}

func (s *SSHClient) Disconnect() {
	if s.client != nil {
		s.client.Close()
	}
}

func (s *SSHClient) GetSFTPClient() (*sftp.Client, error) {
	if s.client == nil {
		return nil, fmt.Errorf("SSH client not connected")
	}

	return sftp.NewClient(s.client)
}
