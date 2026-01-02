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

# Function to check if Go is installed
check_go() {
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed. Please install Go first."
        exit 1
    fi
}

# Function to install dependencies
install_deps() {
    print_info "Installing dependencies..."
    go mod download
    if [ $? -eq 0 ]; then
        print_success "Dependencies installed successfully!"
    else
        print_error "Failed to install dependencies"
        exit 1
    fi
}

# Function to build the application
build() {
    print_info "Building application..."
    go build -o server .
    if [ $? -eq 0 ]; then
        print_success "Build successful! Binary created: ./server"
    else
        print_error "Build failed"
        exit 1
    fi
}

# Function to run the server
run() {
    print_info "Starting server on http://localhost:8080..."
    go run .
}

# Function to run with seeding
run_with_seed() {
    print_warning "This will clear and re-seed the database!"
    read -p "Are you sure? (y/N): " confirm
    if [[ $confirm == [yY] || $confirm == [yY][eE][sS] ]]; then
        print_info "Starting server with database seeding..."
        go run . -seed
    else
        print_info "Cancelled."
    fi
}

# Function to seed the database only (runs and exits)
seed_only() {
    print_warning "This will clear and re-seed chapters, questions, and options!"
    read -p "Are you sure? (y/N): " confirm
    if [[ $confirm == [yY] || $confirm == [yY][eE][sS] ]]; then
        print_info "Seeding database..."
        # Run with seed flag, then immediately kill after seeding is done
        timeout 5 go run . -seed || true
        print_success "Database seeded!"
    else
        print_info "Cancelled."
    fi
}

# Function to reset the database completely
reset_db() {
    print_warning "This will DELETE the entire database (app.db)!"
    read -p "Are you sure? (y/N): " confirm
    if [[ $confirm == [yY] || $confirm == [yY][eE][sS] ]]; then
        if [ -f "app.db" ]; then
            rm app.db
            print_success "Database deleted!"
        else
            print_info "No database file found."
        fi
    else
        print_info "Cancelled."
    fi
}

# Function to run tests
test() {
    print_info "Running tests..."
    go test ./...
}

# Function to check/lint code
lint() {
    print_info "Running go vet..."
    go vet ./...
    if [ $? -eq 0 ]; then
        print_success "No issues found!"
    fi
}

# Function to show database info
db_info() {
    if [ -f "app.db" ]; then
        print_info "Database file: app.db"
        echo ""
        echo "Tables:"
        sqlite3 app.db ".tables"
        echo ""
        echo "Record counts:"
        for table in users chapters progress questions options quiz_progress user_answers resume; do
            count=$(sqlite3 app.db "SELECT COUNT(*) FROM $table;" 2>/dev/null || echo "N/A")
            printf "  %-20s %s\n" "$table:" "$count"
        done
    else
        print_warning "No database file found (app.db)"
    fi
}

# Function to show help
show_help() {
    echo ""
    echo -e "${GREEN}📚 Resume Learning Backend - CLI Tool${NC}"
    echo ""
    echo "Usage: ./run.sh [command]"
    echo ""
    echo "Commands:"
    echo "  run         Start the server (default)"
    echo "  seed        Start server and seed database"
    echo "  seed-only   Seed database without keeping server running"
    echo "  build       Build the binary"
    echo "  install     Install Go dependencies"
    echo "  test        Run tests"
    echo "  lint        Run go vet for linting"
    echo "  reset       Delete database file (app.db)"
    echo "  db-info     Show database info and record counts"
    echo "  help        Show this help message"
    echo ""
    echo "Examples:"
    echo "  ./run.sh              # Start the server"
    echo "  ./run.sh seed         # Start with fresh seeded data"
    echo "  ./run.sh reset && ./run.sh seed  # Full reset and seed"
    echo ""
}

# Main script
check_go

case "${1:-run}" in
    run)
        run
        ;;
    seed)
        run_with_seed
        ;;
    seed-only)
        seed_only
        ;;
    build)
        build
        ;;
    install)
        install_deps
        ;;
    test)
        test
        ;;
    lint)
        lint
        ;;
    reset)
        reset_db
        ;;
    db-info)
        db_info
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
