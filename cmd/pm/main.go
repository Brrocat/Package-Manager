package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"Package-Manager/pkg/archive"
	"Package-Manager/pkg/config"
	"Package-Manager/pkg/ssh"
	"Package-Manager/pkg/version"
)

// Объявляем переменные для флагов
var (
	sshHost     string
	sshPort     string
	sshUser     string
	sshPassword string
	sshKeyFile  string
	remotePath  string
	localPath   string
	verbose     bool
)

func main() {
	// Определяем флаги
	flag.StringVar(&sshHost, "host", "", "SSH host")
	flag.StringVar(&sshPort, "port", "22", "SSH port")
	flag.StringVar(&sshUser, "user", "", "SSH username")
	flag.StringVar(&sshPassword, "password", "", "SSH password")
	flag.StringVar(&sshKeyFile, "key", "", "SSH key file")
	flag.StringVar(&remotePath, "remote-path", "/tmp/packages", "Remote path for packages")
	flag.StringVar(&localPath, "local-path", "./packages", "Local path for packages")
	flag.BoolVar(&verbose, "v", false, "Verbose output")

	flag.Parse()

	if len(flag.Args()) < 2 {
		log.Fatal("Usage: pm [create|update] <config-file> [flags]")
	}

	command := flag.Arg(0)
	configFile := flag.Arg(1)

	if verbose {
		fmt.Printf("Command: %s, Config: %s\n", command, configFile)
		fmt.Printf("Local path: %s\n", localPath)
		fmt.Printf("SSH host: %s\n", sshHost)
	}

	switch command {
	case "create":
		if err := createPackage(configFile); err != nil {
			log.Fatalf("Failed to create package: %v", err)
		}
	case "update":
		if err := updatePackages(configFile); err != nil {
			log.Fatalf("Failed to update packages: %v", err)
		}
	default:
		log.Fatalf("Unknown command: %s", command)
	}
}

func createPackage(configFile string) error {
	packetConfig, err := config.ReadPacketConfig(configFile)
	if err != nil {
		return fmt.Errorf("failed to read packet config: %w", err)
	}

	fmt.Printf("Creating package %s version %s\n", packetConfig.Name, packetConfig.Ver)

	// Create local directory if it doesn't exist
	if err := os.MkdirAll(localPath, 0755); err != nil {
		return fmt.Errorf("failed to create local directory %s: %w", localPath, err)
	}

	if verbose {
		fmt.Printf("Using local path: %s\n", localPath)
	}

	// Collect files
	collector := archive.NewFileCollector()
	files, err := collector.CollectFiles(packetConfig.Targets)
	if err != nil {
		return fmt.Errorf("failed to collect files: %w", err)
	}

	fmt.Printf("Collected %d files\n", len(files))

	if verbose {
		for _, file := range files {
			fmt.Printf("  - %s\n", file)
		}
	}

	// Create archive
	archiveName := fmt.Sprintf("%s-%s.tar.gz", packetConfig.Name, packetConfig.Ver)
	localArchivePath := filepath.Join(localPath, archiveName)

	if verbose {
		fmt.Printf("Creating archive at: %s\n", localArchivePath)
	}

	creator := archive.NewArchiveCreator()
	if err := creator.CreateArchive(files, packetConfig, localArchivePath); err != nil {
		return fmt.Errorf("failed to create archive: %w", err)
	}

	fmt.Printf("Created archive: %s\n", localArchivePath)

	// Upload to SSH server if host provided
	if sshHost != "" {
		sshConfig := &ssh.SSHConfig{
			Host:     sshHost,
			Port:     sshPort,
			Username: sshUser,
			Password: sshPassword,
			KeyFile:  sshKeyFile,
		}

		sshClient := ssh.NewSSHClient(sshConfig)
		if err := sshClient.Connect(); err != nil {
			return fmt.Errorf("failed to connect to SSH: %w", err)
		}
		defer sshClient.Disconnect()

		uploader := ssh.NewSSHUploader(sshClient)
		remoteArchivePath := filepath.Join(remotePath, archiveName)

		if err := uploader.UploadFile(localArchivePath, remoteArchivePath); err != nil {
			return fmt.Errorf("failed to upload archive: %w", err)
		}

		fmt.Printf("Uploaded archive to: %s\n", remoteArchivePath)
	}

	return nil
}

func updatePackages(configFile string) error {
	packagesConfig, err := config.ReadPackagesConfig(configFile)
	if err != nil {
		return fmt.Errorf("failed to read packages config: %w", err)
	}

	fmt.Printf("Updating %d packages\n", len(packagesConfig.Packages))

	// Create local directories if they don't exist
	if err := os.MkdirAll(localPath, 0755); err != nil {
		return fmt.Errorf("failed to create local directory: %w", err)
	}
	extractedPath := filepath.Join(localPath, "extracted")
	if err := os.MkdirAll(extractedPath, 0755); err != nil {
		return fmt.Errorf("failed to create extracted directory: %w", err)
	}

	if verbose {
		fmt.Printf("Local path: %s\n", localPath)
		fmt.Printf("Extracted path: %s\n", extractedPath)
	}

	// Only require SSH if host is provided
	if sshHost == "" {
		fmt.Println("No SSH host provided - skipping download, only local extraction if archives exist")

		// Try to extract local archives if they exist
		extractor := archive.NewArchiveExtractor()
		for _, pkg := range packagesConfig.Packages {
			// Look for local archive files
			pattern := filepath.Join(localPath, pkg.Name+"-*.tar.gz")
			matches, err := filepath.Glob(pattern)
			if err != nil {
				fmt.Printf("Error searching for local archives for %s: %v\n", pkg.Name, err)
				continue
			}

			if len(matches) > 0 {
				localArchivePath := matches[0]
				pkgExtractPath := filepath.Join(extractedPath, pkg.Name)

				fmt.Printf("Found local archive: %s\n", localArchivePath)
				if err := extractor.ExtractArchive(localArchivePath, pkgExtractPath); err != nil {
					fmt.Printf("Failed to extract %s: %v\n", pkg.Name, err)
				} else {
					fmt.Printf("Extracted package to: %s\n", pkgExtractPath)
				}
			} else {
				fmt.Printf("No local archive found for %s\n", pkg.Name)
			}
		}
		return nil
	}

	sshConfig := &ssh.SSHConfig{
		Host:     sshHost,
		Port:     sshPort,
		Username: sshUser,
		Password: sshPassword,
		KeyFile:  sshKeyFile,
	}

	sshClient := ssh.NewSSHClient(sshConfig)
	if err := sshClient.Connect(); err != nil {
		return fmt.Errorf("failed to connect to SSH: %w", err)
	}
	defer sshClient.Disconnect()

	downloader := ssh.NewSSHDownloader(sshClient)
	extractor := archive.NewArchiveExtractor()

	// List available packages on remote server
	remoteFiles, err := downloader.ListFiles(remotePath)
	if err != nil {
		return fmt.Errorf("failed to list remote files: %w", err)
	}

	if verbose {
		fmt.Printf("Available remote files: %v\n", remoteFiles)
	}

	for _, pkg := range packagesConfig.Packages {
		fmt.Printf("Processing package: %s %s\n", pkg.Name, pkg.Ver)

		// Find matching package file
		var matchingFile string
		for _, file := range remoteFiles {
			if strings.HasPrefix(file, pkg.Name+"-") && strings.HasSuffix(file, ".tar.gz") {
				// Extract version from filename
				versionPart := strings.TrimPrefix(file, pkg.Name+"-")
				versionPart = strings.TrimSuffix(versionPart, ".tar.gz")

				condition, err := version.ParseCondition(pkg.Ver)
				if err != nil {
					fmt.Printf("Warning: invalid version condition for %s: %v\n", pkg.Name, err)
					continue
				}

				if version.CheckVersionCondition(versionPart, condition) {
					matchingFile = file
					break
				}
			}
		}

		if matchingFile == "" {
			fmt.Printf("Warning: no matching package found for %s %s\n", pkg.Name, pkg.Ver)
			continue
		}

		// Download package
		remoteFilePath := filepath.Join(remotePath, matchingFile)
		localArchivePath := filepath.Join(localPath, matchingFile)

		if err := downloader.DownloadFile(remoteFilePath, localArchivePath); err != nil {
			return fmt.Errorf("failed to download package %s: %w", pkg.Name, err)
		}

		fmt.Printf("Downloaded package: %s\n", matchingFile)

		// Extract package
		extractPath := filepath.Join(extractedPath, pkg.Name)
		if err := extractor.ExtractArchive(localArchivePath, extractPath); err != nil {
			return fmt.Errorf("failed to extract package %s: %w", pkg.Name, err)
		}

		fmt.Printf("Extracted package to: %s\n", extractPath)
	}

	return nil
}
