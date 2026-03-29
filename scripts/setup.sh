#!/bin/bash
# Setup script for development environment

set -e

echo "🔧 Setting up Nexora development environment..."
echo ""

# Step 1: Configure Git hooks
echo "📌 Configuring Git hooks..."
git config core.hooksPath .githooks
chmod +x .githooks/*
echo "   Git hooks installed!"
echo ""

# Step 2: Download dependencies
echo "📦 Downloading Go dependencies..."
go mod download
echo "   Dependencies downloaded!"
echo ""

# Step 3: Install development tools
echo "🛠️  Installing development tools..."

# golangci-lint (pre-download for faster hook execution)
echo "   - golangci-lint..."
go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.5 2>/dev/null || true

# goimports for formatting
echo "   - goimports..."
go install golang.org/x/tools/cmd/goimports@latest 2>/dev/null || true

echo "   Tools installed!"
echo ""

# Step 4: Verify setup
echo "✅ Setup complete!"
echo ""
echo "Git hooks are now active:"
echo "  - pre-commit: Runs linter before each commit"
echo "  - pre-push: Runs linter + coverage check (min 89%) before push"
echo ""
echo "Available make commands:"
echo "  make lint          - Run linter"
echo "  make test          - Run tests"
echo "  make test-coverage - Run tests with coverage report"
echo "  make fmt           - Format code"
echo "  make check         - Run all checks (lint + test + coverage)"
echo ""

