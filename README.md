# Packet Manager

A simple package manager written in Go that can package files into archives and transfer them via SSH.

## Features

- Package files into tar.gz archives based on configuration
- Upload packages to remote server via SSH/SFTP
- Download packages from remote server via SSH/SFTP
- Extract downloaded packages
- Version management with conditional operators

## Installation

```bash
git clone <repository>
cd packet-manager
go build -o pm ./cmd/pm