# 🍳 SSHef

**Your SSH Connection Chef** - Manage your SSH connections like a master chef!

```
  ███████╗███████╗██╗  ██╗███████╗███████╗
  ██╔════╝██╔════╝██║  ██║██╔════╝██╔════╝
  ███████╗███████╗███████║█████╗  █████╗  
  ╚════██║╚════██║██╔══██║██╔══╝  ██╔══╝  
  ███████║███████║██║  ██║███████╗██║     
  ╚══════╝╚══════╝╚═╝  ╚═╝╚══════╝╚═╝     
```

SSHef is a beautiful CLI tool to store, organize, and manage your SSH connections locally. Works on **Windows**, **macOS**, and **Linux**!

## ✨ Features

- 🔐 **Secure Storage** - Connections stored locally with proper permissions
- 🔑 **Multiple Auth Methods** - Support for passwords, SSH keys, and SSH agent
- 🏷️ **Tags** - Organize connections with custom tags
- 🔍 **Search** - Quickly find connections by name, host, or tags
- 📤 **Export/Import** - Backup and share your connections
- 🎨 **Beautiful CLI** - Colored output and intuitive interface
- 🖥️ **Cross-Platform** - Works on Windows, macOS, and Linux
- 🖱️ **Interactive Mode** - Browse and select connections with arrow keys

## 📦 Installation

### 🪟 Windows

**Option 1: PowerShell Installer (Recommended)**
```powershell
# Run in PowerShell (as Administrator)
.\install-windows.ps1
```

**Option 2: Manual Build**
```powershell
# Make sure Go is installed: winget install GoLang.Go
git clone https://github.com/Last-dreamer/sshef.git
cd sshef
go mod tidy
go build -o sshef.exe

# Move to a folder in your PATH, or add current folder to PATH
mkdir "$env:USERPROFILE\bin" -Force
move sshef.exe "$env:USERPROFILE\bin\"
```

**Option 3: Using Go Install**
```powershell
go install github.com/Last-dreamer/sshef@latest
```

### 🍎 macOS

```bash
# Using Go
go install github.com/Last-dreamer/sshef@latest

# Or from source
git clone https://github.com/Last-dreamer/sshef.git
cd sshef
go build -o sshef
sudo mv sshef /usr/local/bin/
```

### 🐧 Linux

```bash
# Using Go
go install github.com/Last-dreamer/sshef@latest

# Or from source
git clone https://github.com/Last-dreamer/sshef.git
cd sshef
go build -o sshef
sudo mv sshef /usr/local/bin/
```

### Download Binary

Download the latest binary for your OS from the [Releases](https://github.com/Last-dreamer/sshef/releases) page.

## 🚀 Quick Start

### Add your first connection

```bash
# Interactive mode
sshef add myserver

# Or with flags
sshef add myserver -H 192.168.1.100 -u root -p 22
```

### List all connections

```bash
sshef list

# Interactive mode (select with arrow keys)
sshef list -i
```

### Connect to a server

```bash
sshef connect myserver

# Or interactive browser
sshef connect
```

## 📖 Commands

| Command | Aliases | Description |
|---------|---------|-------------|
| `sshef add [name]` | | Add a new SSH connection |
| `sshef list` | `ls`, `l` | List all saved connections |
| `sshef list -i` | | Interactive mode - select and connect |
| `sshef connect [name]` | `c`, `ssh` | Connect to a saved server |
| `sshef connect` | | Interactive browser |
| `sshef show [name]` | `info`, `view` | Show connection details |
| `sshef remove [name]` | `rm`, `del` | Remove a connection |
| `sshef search [query]` | `find`, `s` | Search connections |
| `sshef export` | | Export connections to JSON |
| `sshef import [file]` | | Import connections from JSON |
| `sshef version` | | Show version information |

## 🔐 Authentication Methods

SSHef supports three authentication methods:

1. **SSH Key** - Specify a path to your private key
2. **Password** - Stored locally (requires `sshpass` for auto-login on Linux/macOS)
3. **SSH Agent** - Uses your system's SSH agent

### 🪟 Windows Prerequisites

Windows 10/11 has OpenSSH built-in! To verify:
```powershell
ssh -V
```

If not installed:
```powershell
# Run PowerShell as Administrator
Add-WindowsCapability -Online -Name OpenSSH.Client~~~~0.0.1.0
```

**SSH Key Location on Windows:** `C:\Users\YourName\.ssh\id_rsa`

### 🍎🐧 macOS/Linux Password Authentication

For password authentication, you need `sshpass` installed:

```bash
# Ubuntu/Debian
sudo apt install sshpass

# macOS
brew install hudochenkov/sshpass/sshpass
```

## 📁 Configuration

Connections are stored locally:

| OS | Location |
|----|----------|
| Windows | `C:\Users\YourName\.sshef\connections.json` |
| macOS | `~/.sshef/connections.json` |
| Linux | `~/.sshef/connections.json` |

## 🏷️ Using Tags

```bash
# Add with tags
sshef add production-db -t production,database

# Search by tag
sshef search production
```

## 📤 Backup & Restore

```bash
# Export all connections
sshef export -o my-backup.json

# Import connections
sshef import my-backup.json
```

## 🛠️ Building from Source

```bash
git clone https://github.com/Last-dreamer/sshef.git
cd sshef
go mod tidy
go build -o sshef
./sshef
```

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [Cobra](https://github.com/spf13/cobra) - CLI framework
- [Charm](https://github.com/charmbracelet) - Beautiful TUI libraries
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions
- [Bubbletea](https://github.com/charmbracelet/bubbletea) - TUI framework

---

Made with ❤️ by [Muhammad Asim](https://github.com/Last-dreamer)
