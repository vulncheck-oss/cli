#!/bin/bash

INSTALL_MODE=""

# Parse command line arguments
for arg in "$@"
do
    case $arg in
        --version=*)
        SPECIFIED_VERSION="${arg#*=}"
        shift # Remove --version= from processing
        ;;
        --sudo)
        INSTALL_MODE="sudo"
        shift
        ;;
        --non-sudo)
        INSTALL_MODE="non-sudo"
        shift
        ;;
        --help|-h)
        echo "Usage: $0 [OPTIONS]"
        echo ""
        echo "Options:"
        echo "  --sudo          Install system-wide (requires sudo)"
        echo "  --non-sudo      Install for current user only (no sudo required)"
        echo "  --version=X.Y.Z Install specific version instead of latest"
        echo "  --help, -h      Show this help message"
        exit 0
        ;;
    esac
done

if [ -n "$SPECIFIED_VERSION" ]; then
    # Accept "v1.2.3" as well as "1.2.3". The value goes into a download URL
    # and a filename, so hold it to the shape of a release version.
    VERSION="${SPECIFIED_VERSION#v}"
    if ! [[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.]+)?$ ]]; then
        echo "Invalid version: $SPECIFIED_VERSION (expected X.Y.Z)"
        exit 1
    fi
    echo "Using specified version: $VERSION"
else
    # Fetch the latest version from GitHub
    echo "Fetching latest version..."
    VERSION=$(curl -fsSL https://api.github.com/repos/vulncheck-oss/cli/releases/latest | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/' | sed 's/v//')

    if ! [[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.]+)?$ ]]; then
        echo "Failed to fetch the latest version. Please check your internet connection and try again."
        exit 1
    fi

    echo "Latest version: $VERSION"
fi

# Detect the operating system and architecture
if [[ "$OSTYPE" == "darwin"* ]]; then
    OS="macOS"
    DEFAULT_INSTALL_DIR="/usr/local/bin"
    LOCAL_INSTALL_DIR="$HOME/.local/bin"
    if [[ $(uname -m) == "arm64" ]]; then
        ARCH="arm64"
    else
        ARCH="amd64"
    fi
elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    OS="Linux"
    case "$(uname -m)" in
        x86_64|amd64)         ARCH="amd64" ;;
        i386|i686)            ARCH="386" ;;
        aarch64|arm64)        ARCH="arm64" ;;
        armv6*|armv7*|armhf)  ARCH="armv6" ;;
        *)
            echo "Unsupported Linux architecture: $(uname -m)"
            echo "Supported: x86_64, i386/i686, aarch64/arm64, armv6/armv7"
            exit 1
            ;;
    esac
    DEFAULT_INSTALL_DIR="/usr/local/bin"
    LOCAL_INSTALL_DIR="$HOME/.local/bin"
elif [[ "$OSTYPE" == "msys" || "$OSTYPE" == "win32" ]]; then
    OS="Windows"
    case "$(uname -m)" in
        x86_64|amd64)   ARCH="amd64" ;;
        i386|i686)      ARCH="386" ;;
        aarch64|arm64)  ARCH="arm64" ;;
        *)
            echo "Unsupported Windows architecture: $(uname -m)"
            echo "Supported: x86_64, i386/i686, aarch64/arm64"
            exit 1
            ;;
    esac
    DEFAULT_INSTALL_DIR="/c/Windows/System32"
    LOCAL_INSTALL_DIR="$USERPROFILE/bin"
else
    echo "Unsupported operating system"
    exit 1
fi

# Ask user for installation preference (skip for Windows as it doesn't use sudo)
if [[ "$OS" != "Windows" ]]; then
    if [[ -z "$INSTALL_MODE" ]]; then
        echo ""
        echo "Installation Options:"
        echo "1) System-wide installation (requires sudo) - installs to $DEFAULT_INSTALL_DIR"
        echo "2) Local user installation (no sudo required) - installs to $LOCAL_INSTALL_DIR"
        echo ""
        echo "To skip this prompt in the future, use --sudo or --non-sudo flags"
        echo ""
        
        # Read from /dev/tty to work even when script is piped
        if [[ -t 0 ]] || [[ -e /dev/tty ]]; then
            echo -n "Please select an option (1 or 2): "
            read install_choice < /dev/tty
        else
            # Fallback if /dev/tty is not available
            echo "Unable to read user input. Please use --sudo or --non-sudo flag."
            echo "Example: curl -sSL ... | bash -s -- --non-sudo"
            exit 1
        fi
        
        case $install_choice in
            1)
                INSTALL_DIR="$DEFAULT_INSTALL_DIR"
                SYSTEM_WIDE=true
                echo "Selected: System-wide installation"
                ;;
            2)
                INSTALL_DIR="$LOCAL_INSTALL_DIR"
                SYSTEM_WIDE=false
                echo "Selected: Local user installation"
                ;;
            *)
                echo "Invalid choice. Please run the script again and select 1 or 2."
                exit 1
                ;;
        esac
    else
        case $INSTALL_MODE in
            "sudo")
                INSTALL_DIR="$DEFAULT_INSTALL_DIR"
                SYSTEM_WIDE=true
                echo "Selected: System-wide installation (via --sudo flag)"
                ;;
            "non-sudo")
                INSTALL_DIR="$LOCAL_INSTALL_DIR"
                SYSTEM_WIDE=false
                echo "Selected: Local user installation (via --non-sudo flag)"
                ;;
        esac
    fi
else
    # Windows doesn't need this choice
    INSTALL_DIR="$DEFAULT_INSTALL_DIR"
    SYSTEM_WIDE=true
fi

# Set the appropriate filename based on the OS and architecture
if [[ "$OS" == "macOS" ]]; then
    FILENAME="vulncheck_${VERSION}_macOS_${ARCH}.zip"
elif [[ "$OS" == "Linux" ]]; then
    FILENAME="vulncheck_${VERSION}_linux_${ARCH}.tar.gz"
elif [[ "$OS" == "Windows" ]]; then
    FILENAME="vulncheck_${VERSION}_windows_${ARCH}.zip"
fi

# Download URL
URL="https://github.com/vulncheck-oss/cli/releases/download/v${VERSION}/${FILENAME}"

CHECKSUMS="vulncheck_${VERSION}_checksums.txt"
CHECKSUMS_URL="https://github.com/vulncheck-oss/cli/releases/download/v${VERSION}/${CHECKSUMS}"

# Create a temporary directory. Everything below happens inside it, so stop if
# it could not be created or entered: carrying on would download and unpack
# into whatever directory this script was run from.
TEMP_DIR=$(mktemp -d) || { echo "Failed to create a temporary directory."; exit 1; }
cd "$TEMP_DIR" || { echo "Failed to enter $TEMP_DIR."; exit 1; }
trap 'cd / 2>/dev/null; rm -rf "$TEMP_DIR"' EXIT

# Download the file. -f makes curl fail on an HTTP error instead of saving the
# error page under the archive's name.
echo "Downloading $FILENAME..."
if command -v curl >/dev/null 2>&1; then
    curl -fLO "$URL"
else
    # Git Bash normally ships curl; fall back to PowerShell where it does not.
    powershell -Command "Invoke-WebRequest -Uri '$URL' -OutFile '$FILENAME'"
fi
if [ $? -ne 0 ] || [ ! -s "$FILENAME" ]; then
    echo "Failed to download $URL"
    exit 1
fi

# Verify the archive against the checksum manifest published with the release
# before anything in it is unpacked or installed.
echo "Verifying checksum..."
VERIFY=true
if command -v curl >/dev/null 2>&1; then
    curl -fsSLO "$CHECKSUMS_URL"
else
    powershell -Command "Invoke-WebRequest -Uri '$CHECKSUMS_URL' -OutFile '$CHECKSUMS'"
fi
if [ $? -ne 0 ] || [ ! -s "$CHECKSUMS" ]; then
    if [ -n "$SPECIFIED_VERSION" ]; then
        # Releases before 1.2.0 were published without a manifest. A version
        # asked for by name is still installed, with the gap stated.
        echo "WARNING: release v$VERSION has no checksum manifest at"
        echo "  $CHECKSUMS_URL"
        echo "so this download cannot be verified. Continuing because the version was requested explicitly."
        VERIFY=false
    else
        echo "Failed to download the checksum manifest from $CHECKSUMS_URL"
        echo "The download cannot be verified, so it was not installed."
        exit 1
    fi
fi

if [ "$VERIFY" = true ]; then
    EXPECTED_SUM=$(awk -v f="$FILENAME" '{ name = $2; sub(/^\*/, "", name) } name == f { print $1; exit }' "$CHECKSUMS")
    if [ -z "$EXPECTED_SUM" ]; then
        echo "The checksum manifest has no entry for $FILENAME, so it was not installed."
        exit 1
    fi

    if command -v sha256sum >/dev/null 2>&1; then
        ACTUAL_SUM=$(sha256sum "$FILENAME" | awk '{ print $1 }')
    elif command -v shasum >/dev/null 2>&1; then
        ACTUAL_SUM=$(shasum -a 256 "$FILENAME" | awk '{ print $1 }')
    elif command -v openssl >/dev/null 2>&1; then
        ACTUAL_SUM=$(openssl dgst -sha256 "$FILENAME" | awk '{ print $NF }')
    else
        echo "None of sha256sum, shasum or openssl is available, so the download"
        echo "cannot be verified and was not installed."
        exit 1
    fi
    # sha256sum marks a filename it had to escape with a leading backslash.
    ACTUAL_SUM="${ACTUAL_SUM#\\}"

    if [ "$(printf '%s' "$ACTUAL_SUM" | tr 'A-F' 'a-f')" != "$(printf '%s' "$EXPECTED_SUM" | tr 'A-F' 'a-f')" ]; then
        echo "Checksum mismatch for $FILENAME"
        echo "  expected: $EXPECTED_SUM"
        echo "  actual:   $ACTUAL_SUM"
        echo "The download is corrupt or has been tampered with. Nothing was installed."
        exit 1
    fi
    echo "Checksum verified."
fi

# Extract the contents
echo "Extracting..."
if [[ "$FILENAME" == *.zip ]]; then
    unzip -q "$FILENAME" || { echo "Failed to extract $FILENAME"; exit 1; }
elif [[ "$FILENAME" == *.tar.gz ]]; then
    tar -xzf "$FILENAME" || { echo "Failed to extract $FILENAME"; exit 1; }
fi

# Get the name of the extracted folder
EXTRACTED_FOLDER="${FILENAME%.*}"
if [[ "$FILENAME" == *.tar.gz ]]; then
    EXTRACTED_FOLDER="${EXTRACTED_FOLDER%.tar}"
fi

# Explain sudo usage for system-wide installation
if [[ "$OS" != "Windows" ]] && [[ "$SYSTEM_WIDE" == true ]]; then
    echo ""
    echo "To install vulncheck system-wide, we need to copy the binary to $INSTALL_DIR."
    echo "This requires administrator privileges."
    echo "You will be prompted for your password to perform this action."
    echo "This allows all users on this system to use the vulncheck command."
    echo "Press Ctrl+C to cancel the installation if you don't want to proceed."
    echo ""
fi

# Ensure the install directory exists
if [[ ! -d "$INSTALL_DIR" ]]; then
    echo "Creating directory $INSTALL_DIR..."
    if [[ "$SYSTEM_WIDE" == true ]] && [[ "$OS" != "Windows" ]]; then
        sudo mkdir -p "$INSTALL_DIR"
    else
        mkdir -p "$INSTALL_DIR"
    fi
fi

# Copy the binary to the install directory
echo "Installing vulncheck to $INSTALL_DIR..."
if [[ "$OS" == "Windows" ]]; then
    mv "$EXTRACTED_FOLDER/bin/vulncheck.exe" "$INSTALL_DIR" || { echo "Failed to install vulncheck to $INSTALL_DIR"; exit 1; }
elif [[ "$SYSTEM_WIDE" == true ]]; then
    sudo mv "$EXTRACTED_FOLDER/bin/vulncheck" "$INSTALL_DIR" || { echo "Failed to install vulncheck to $INSTALL_DIR"; exit 1; }
else
    mv "$EXTRACTED_FOLDER/bin/vulncheck" "$INSTALL_DIR" || { echo "Failed to install vulncheck to $INSTALL_DIR"; exit 1; }
    # Make sure it's executable for local installs
    chmod +x "$INSTALL_DIR/vulncheck"
fi

# Install the bundled man pages and shell completions. The archive's share/ tree already mirrors
# the layout these belong in, so it copies across wholesale. Without this the binary installs
# fine but `man vulncheck` and tab completion silently do not work, even though the files were
# sitting in the archive all along.
SHARE_DIR=""
if [[ -d "$EXTRACTED_FOLDER/share" ]]; then
    if [[ "$OS" == "Windows" ]]; then
        # Alongside the binary, matching install.ps1.
        SHARE_DIR="$INSTALL_DIR/share"
        mkdir -p "$SHARE_DIR"
        cp -R "$EXTRACTED_FOLDER/share/." "$SHARE_DIR/"
    else
        # INSTALL_DIR is a bin directory, so these belong one level up beside it:
        # /usr/local/bin -> /usr/local/share, ~/.local/bin -> ~/.local/share
        SHARE_DIR="$(dirname "$INSTALL_DIR")/share"
        echo "Installing man pages and completions to $SHARE_DIR..."
        if [[ "$SYSTEM_WIDE" == true ]]; then
            sudo mkdir -p "$SHARE_DIR"
            sudo cp -R "$EXTRACTED_FOLDER/share/." "$SHARE_DIR/"
        else
            mkdir -p "$SHARE_DIR"
            cp -R "$EXTRACTED_FOLDER/share/." "$SHARE_DIR/"
        fi
    fi
fi

# Clean up. The EXIT trap removes the temporary directory on every path out,
# including the failures above.
cd / 2>/dev/null
rm -rf "$TEMP_DIR"

echo "Installation complete!"
echo ""

if [[ "$OS" == "Windows" ]]; then
    echo "The vulncheck binary has been installed to $INSTALL_DIR."
    echo "This directory should already be in your system's PATH."
    echo "You can run it by typing 'vulncheck' in your command prompt or PowerShell."
elif [[ "$SYSTEM_WIDE" == true ]]; then
    echo "The vulncheck binary has been installed to $INSTALL_DIR, which is already in your system's PATH."
    echo "You can run it by typing 'vulncheck' in your terminal."
else
    echo "The vulncheck binary has been installed to $INSTALL_DIR."
    echo ""
    # Check if local bin is in PATH
    if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
        echo "⚠️  WARNING: $INSTALL_DIR is not in your PATH."
        echo ""
        echo "To use vulncheck, you need to add this directory to your PATH."
        echo "Add one of the following lines to your shell configuration file:"
        echo ""
        if [[ -f "$HOME/.bashrc" ]] || [[ "$SHELL" == *"bash"* ]]; then
            echo "For bash (~/.bashrc):"
            echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
        fi
        if [[ -f "$HOME/.zshrc" ]] || [[ "$SHELL" == *"zsh"* ]]; then
            echo "For zsh (~/.zshrc):"
            echo "  export PATH=\"\$HOME/.local/bin:\$PATH\""
        fi
        echo ""
        echo "After adding the line, reload your shell configuration:"
        echo "  source ~/.bashrc  # or ~/.zshrc"
        echo ""
        echo "Alternatively, you can run vulncheck using its full path:"
        echo "  $INSTALL_DIR/vulncheck"
    else
        echo "You can now use 'vulncheck' command."
    fi

    if [[ -n "$SHARE_DIR" ]]; then
        echo ""
        echo "Man pages and completions were installed to $SHARE_DIR."
        if [[ "$SHELL" == *zsh* ]]; then
            echo ""
            echo "zsh only loads completions from directories in its fpath. If tab completion"
            echo "doesn't work, add this to ~/.zshrc before 'compinit':"
            echo "  fpath=($SHARE_DIR/zsh/site-functions \$fpath)"
        fi
    fi
fi
