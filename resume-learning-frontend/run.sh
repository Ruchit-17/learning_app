#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Get the directory where this script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Function to print colored output
print_info() { echo -e "${BLUE}ℹ️  $1${NC}"; }
print_success() { echo -e "${GREEN}✅ $1${NC}"; }
print_warning() { echo -e "${YELLOW}⚠️  $1${NC}"; }
print_error() { echo -e "${RED}❌ $1${NC}"; }

# Function to check if Node is installed
check_node() {
    if ! command -v node &> /dev/null; then
        print_error "Node.js is not installed. Please install Node.js first."
        exit 1
    fi
    if ! command -v npm &> /dev/null; then
        print_error "npm is not installed. Please install npm first."
        exit 1
    fi
}

# Function to install dependencies
install_deps() {
    print_info "Installing dependencies..."
    npm install
    if [ $? -eq 0 ]; then
        print_success "Dependencies installed successfully!"
    else
        print_error "Failed to install dependencies"
        exit 1
    fi
}

# Function to run the dev server
run() {
    print_info "Starting Vite dev server on http://localhost:5173..."
    npm run dev
}

# Function to build for production
build() {
    print_info "Building for production..."
    npm run build
    if [ $? -eq 0 ]; then
        print_success "Build successful! Output in ./dist"
    else
        print_error "Build failed"
        exit 1
    fi
}

# Function to preview production build
preview() {
    print_info "Starting preview server..."
    npm run preview
}

# Function to run linting
lint() {
    print_info "Running ESLint..."
    npm run lint
}

# Function to clean build artifacts and node_modules
clean() {
    print_warning "This will delete node_modules and dist folders!"
    read -p "Are you sure? (y/N): " confirm
    if [[ $confirm == [yY] || $confirm == [yY][eE][sS] ]]; then
        rm -rf node_modules dist
        print_success "Cleaned!"
    else
        print_info "Cancelled."
    fi
}

# Function to show help
show_help() {
    echo ""
    echo -e "${GREEN}📚 Resume Learning Frontend - CLI Tool${NC}"
    echo ""
    echo "Usage: ./run.sh [command]"
    echo ""
    echo "Commands:"
    echo "  run         Start the Vite dev server (default)"
    echo "  build       Build for production"
    echo "  preview     Preview the production build"
    echo "  install     Install npm dependencies"
    echo "  lint        Run ESLint"
    echo "  clean       Remove node_modules and dist"
    echo "  help        Show this help message"
    echo ""
    echo "Examples:"
    echo "  ./run.sh              # Start dev server"
    echo "  ./run.sh build        # Build for production"
    echo ""
}

# Main script
check_node

case "${1:-run}" in
    run|dev)
        run
        ;;
    build)
        build
        ;;
    preview)
        preview
        ;;
    install)
        install_deps
        ;;
    lint)
        lint
        ;;
    clean)
        clean
        ;;
    help|--help|-h)
        show_help
        ;;
    *)
        print_error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac
