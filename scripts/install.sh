#!/bin/sh
print_black() {
    echo -e "\033[30m$1\033[0m"
}

print_red() {
    echo -e "\033[31m$1\033[0m"
}

print_green() {
    echo -e "\033[32m$1\033[0m"
}

print_yellow() {
    echo -e "\033[33m$1\033[0m"
}

print_blue() {
    echo -e "\033[34m$1\033[0m"
}

print_magenta() {
    echo -e "\033[35m$1\033[0m"
}

print_cyan() {
    echo -e "\033[36m$1\033[0m"
}

print_grey() {
    echo -e "\033[37m$1\033[0m"
}

print_white() {
    echo "$1"
}

clear
PROGRAM="Badelgram"

PROJECT_REPO="kobe-koto/Badelgram"
PROJECT_URL="https://github.com/$PROJECT_REPO"
PROJECT_API_URL="https://api.github.com/repos/$PROJECT_REPO"

service="$PROGRAM"
offline=0

print_cyan "$PROGRAM installation script"

# Read parameters
{
    # Parse parameters
    while [ $# -gt 0 ]; do
        case $1 in
        --service)
            service=$2
            shift
            ;;
        --version)
            version=$2
            shift
            ;;
        --offline)
            offline=1
            ;;
        *)
            print_red " Unknown parameter: $1"
            exit 2
            ;;
        esac
        shift
    done

    # Check parameters validity
    {
        if [ -z "$service" ]; then
            print_red " Parameter 'service' not found"
            exit 2
        fi
    }
}

# Check system
{
    print_yellow " ** Checking system info..."

    if [ "$(id -u)" -ne 0 ]; then
        print_red "Please run this script as root"
        exit 1
    fi

    # Check architecture
    case $(uname -m) in
    x86_64)
        arch="amd64"
        ;;
    armv7*)
        arch="armv7"
        ;;
    aarch64)
        arch="arm64"
        ;;
    s390x)
        arch="s390x"
        ;;
    *)
        print_red " Unsupported architecture"
        exit 1
        ;;
    esac

    # Check systemd
    command -V systemctl >/dev/null
    if [ "$?" -ne 0 ]; then
        print_red "Not found systemd"
        exit 1
    fi

    systemd_version=$(systemctl --version | sed -n '1s/^systemd \([0-9][0-9]*\).*/\1/p')
    if [ -z "$systemd_version" ] || [ "$systemd_version" -lt 247 ]; then
        print_red "systemd 247 or newer is required for DynamicUser and configuration credentials"
        exit 1
    fi

    # Check installed
    while [ -f "/etc/systemd/system/$service.service" ] || [ -d "/opt/$service" ] || [ -e "/var/lib/$service" ] || [ -L "/var/lib/$service" ] || [ -e "/var/lib/private/$service" ] || [ "$service" == "all" ]; do
        read -ep " Service '$service' exists or invalid, please enter a new service name: " service
    done
}

# Install program
{
    # Prepare program package
    if [ -n "$version" ]; then
        tag="v${version#v}"
    elif [ "$offline" -eq 0 ]; then
        print_yellow " ** Checking release info..."
        tag=$(curl -fsSL "$PROJECT_API_URL/releases/latest" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p')
        if [ -z "$tag" ]; then
            print_red "Unable to find a release at $PROJECT_URL/releases"
            exit 1
        fi
    fi

    download_url="$PROJECT_URL/releases"
    if [ -n "$tag" ]; then
        download_url="$PROJECT_URL/releases/download/$tag/${PROGRAM}_${tag#v}_linux_${arch}.tar.gz"
    fi

    if [ "$offline" -eq 0 ]; then
        # Download release
        {
            print_yellow " ** Downloading release $tag..."

            if ! curl -fL -o "/tmp/$PROGRAM.tar.gz" "$download_url"; then
                print_red "Download failed"
                exit 1
            fi
        }
    else
        print_yellow " ** Offline installation..."

        print_white " Please download package, rename it to '$PROGRAM.tar.gz' and upload it to /tmp"
        print_white " Download from: $download_url"
        print_white ""

        read -ep " Press [Enter] to continue installation..."
        while [ ! -f "/tmp/$PROGRAM.tar.gz" ]; do
            print_red " File not exists!"
            print_white " Please upload '$PROGRAM.tar.gz' to /tmp"

            read -ep " Press [Enter] to continue installation..."
        done
    fi

    # Decompress package
    {
        TMP_DIR=$(mktemp -d)
        if [ -z "$TMP_DIR" ]; then
            TMP_DIR="/tmp/$PROGRAM"
            mkdir -p $TMP_DIR
        fi

        tar -xzf /tmp/$PROGRAM.tar.gz -C $TMP_DIR
        if [ $? -ne 0 ] || [ ! -f "$TMP_DIR/$PROGRAM" ] || [ ! -f "$TMP_DIR/systemd/$PROGRAM.service" ]; then
            print_red "Decompression failed"

            rm -rf $TMP_DIR
            exit 1
        fi

        if ! install -d -m 755 "/opt/$service" || ! install -m 755 "$TMP_DIR/$PROGRAM" "/opt/$service/$PROGRAM"; then
            print_red "Unable to install program"
            rm -rf "$TMP_DIR"
            exit 1
        fi

        [ -d "$TMP_DIR/examples" ] && cp -rf $TMP_DIR/examples /opt/$service/examples

        if ! install -m 644 "$TMP_DIR/systemd/$PROGRAM.service" "/etc/systemd/system/$service.service"; then
            print_red "Unable to install systemd unit"
            rm -rf "$TMP_DIR"
            exit 1
        fi

        rm -f /tmp/$PROGRAM.tar.gz
        rm -rf $TMP_DIR
    }

    # Configure program
    {
        print_yellow " Please create '/opt/$service/config.json' as root with mode 600, then run 'systemctl enable --now $service'"
        print_white " The service uses a dynamic user; relative SQLite paths are stored under /var/lib/$service"
    }
}

# Finish installation
{
    print_yellow " ** Finishing installation..."

    systemctl daemon-reload
}

print_green "$PROGRAM installed successfully"
