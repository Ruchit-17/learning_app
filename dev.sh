#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Get the directory where this script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

BACKEND_DIR="$SCRIPT_DIR/resume-learning-backend"
FRONTEND_DIR="$SCRIPT_DIR/resume-learning-frontend"

# Function to print colored output
print_info() { echo -e "${BLUE}ℹ️  $1${NC}"; }
print_success() { echo -e "${GREEN}✅ $1${NC}"; }
print_warning() { echo -e "${YELLOW}⚠️  $1${NC}"; }
print_error() { echo -e "${RED}❌ $1${NC}"; }
print_header() { echo -e "\n${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"; echo -e "${CYAN}  $1${NC}"; echo -e "${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}\n"; }

# Store PIDs for cleanup
BACKEND_PID=""
FRONTEND_PID=""

# Cleanup function
cleanup() {
    echo ""
    print_info "Shutting down..."
    
    if [ -n "$BACKEND_PID" ]; then
        kill $BACKEND_PID 2>/dev/null
        print_info "Backend stopped"
    fi
    
    if [ -n "$FRONTEND_PID" ]; then
        kill $FRONTEND_PID 2>/dev/null
        print_info "Frontend stopped"
    fi
    
    # Kill any remaining processes on our ports
    lsof -ti:8080 | xargs kill -9 2>/dev/null
    lsof -ti:5173 | xargs kill -9 2>/dev/null
    
    print_success "All services stopped!"
    exit 0
}

# Set up trap for cleanup
trap cleanup SIGINT SIGTERM

# Function to check dependencies
check_deps() {
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed"
        exit 1
    fi
    if ! command -v node &> /dev/null; then
        print_error "Node.js is not installed"
        exit 1
    fi
    print_success "All dependencies found"
}

# Function to install all dependencies
install_all() {
    print_header "Installing All Dependencies"
    
    print_info "Installing backend dependencies..."
    cd "$BACKEND_DIR" && go mod download
    
    print_info "Installing frontend dependencies..."
    cd "$FRONTEND_DIR" && npm install
    
    print_success "All dependencies installed!"
}

# Function to run both services
run_all() {
    print_header "Starting Resume Learning App"
    
    check_deps
    
    # Start backend
    print_info "Starting backend on http://localhost:8080..."
    cd "$BACKEND_DIR" && go run . &
    BACKEND_PID=$!
    
    # Wait a moment for backend to start
    sleep 2
    
    # Start frontend
    print_info "Starting frontend on http://localhost:5173..."
    cd "$FRONTEND_DIR" && npm run dev &
    FRONTEND_PID=$!
    
    echo ""
    print_success "Both services are running!"
    echo ""
    echo -e "  ${GREEN}Frontend:${NC} http://localhost:5173"
    echo -e "  ${GREEN}Backend:${NC}  http://localhost:8080"
    echo ""
    print_info "Press Ctrl+C to stop both services"
    echo ""
    
    # Wait for both processes
    wait
}

# Function to run with seeded database
run_with_seed() {
    print_header "Starting Resume Learning App (with fresh seed)"
    
    check_deps
    
    # Seed and start backend
    print_info "Starting backend with database seeding..."
    cd "$BACKEND_DIR" && go run . -seed &
    BACKEND_PID=$!
    
    sleep 3
    
    # Start frontend
    print_info "Starting frontend on http://localhost:5173..."
    cd "$FRONTEND_DIR" && npm run dev &
    FRONTEND_PID=$!
    
    echo ""
    print_success "Both services are running with fresh seeded data!"
    echo ""
    echo -e "  ${GREEN}Frontend:${NC} http://localhost:5173"
    echo -e "  ${GREEN}Backend:${NC}  http://localhost:8080"
    echo ""
    print_info "Press Ctrl+C to stop both services"
    echo ""
    
    wait
}

# Function to run only backend
run_backend() {
    print_info "Starting backend on http://localhost:8080..."
    cd "$BACKEND_DIR" && go run .
}

# Function to run only frontend
run_frontend() {
    print_info "Starting frontend on http://localhost:5173..."
    cd "$FRONTEND_DIR" && npm run dev
}

# Function to build both
build_all() {
    print_header "Building Both Projects"
    
    print_info "Building backend..."
    cd "$BACKEND_DIR" && go build -o server .
    print_success "Backend built: resume-learning-backend/server"
    
    print_info "Building frontend..."
    cd "$FRONTEND_DIR" && npm run build
    print_success "Frontend built: resume-learning-frontend/dist"
}

# Function to reset everything
reset_all() {
    print_warning "This will reset the database!"
    read -p "Are you sure? (y/N): " confirm
    if [[ $confirm == [yY] || $confirm == [yY][eE][sS] ]]; then
        rm -f "$BACKEND_DIR/app.db"
        print_success "Database reset!"
    else
        print_info "Cancelled."
    fi
}

# Function to show status
status() {
    echo ""
    print_header "Service Status"
    
    # Check backend
    if lsof -ti:8080 &>/dev/null; then
        echo -e "  ${GREEN}●${NC} Backend (port 8080): Running"
    else
        echo -e "  ${RED}○${NC} Backend (port 8080): Stopped"
    fi
    
    # Check frontend
    if lsof -ti:5173 &>/dev/null; then
        echo -e "  ${GREEN}●${NC} Frontend (port 5173): Running"
    else
        echo -e "  ${RED}○${NC} Frontend (port 5173): Stopped"
    fi
    
    # Check database
    echo ""
    if [ -f "$BACKEND_DIR/app.db" ]; then
        echo -e "  ${GREEN}●${NC} Database: Exists"
    else
        echo -e "  ${YELLOW}○${NC} Database: Not created (run with 'seed' to create)"
    fi
    echo ""
}

# Function to stop all services
stop_all() {
    print_info "Stopping all services..."
    lsof -ti:8080 | xargs kill -9 2>/dev/null
    lsof -ti:5173 | xargs kill -9 2>/dev/null
    print_success "All services stopped!"
}

# Function to show help
show_help() {
    echo ""
    echo -e "${GREEN}📚 Resume Learning App - Master CLI Tool${NC}"
    echo ""
    echo "Usage: ./dev.sh [command]"
    echo ""
    echo "Commands:"
    echo "  run         Start both backend and frontend (default)"
    echo "  seed        Start both with fresh seeded database"
    echo "  backend     Start only the backend"
    echo "  frontend    Start only the frontend"
    echo "  build       Build both projects"
    echo "  install     Install all dependencies"
    echo "  reset       Reset the database"
    echo "  status      Check if services are running"
    echo "  stop        Stop all running services"
    echo "  help        Show this help message"
    echo ""
    echo "Examples:"
    echo "  ./dev.sh              # Start both services"
    echo "  ./dev.sh seed         # Fresh start with seeded data"
    echo "  ./dev.sh status       # Check what's running"
    echo ""
}

# Main script
case "${1:-run}" in
    run|start)
        run_all
        ;;
    seed)
        run_with_seed
        ;;
    backend)
        run_backend
        ;;
    frontend)
        run_frontend
        ;;
    build)
        build_all
        ;;
    install)
        install_all
        ;;
    reset)
        reset_all
        ;;
    status)
        status
        ;;
    stop)
        stop_all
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
