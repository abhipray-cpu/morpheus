# Contributing to Morpheus Library

Thank you for your interest in contributing to Morpheus! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Coding Standards](#coding-standards)
- [Testing](#testing)
- [Commit Guidelines](#commit-guidelines)
- [Pull Request Process](#pull-request-process)
- [Issue Reporting](#issue-reporting)
- [Documentation](#documentation)

---

## Code of Conduct

We are committed to providing a welcoming and inclusive environment. Please:

- Be respectful and considerate in all interactions
- Welcome diverse perspectives and experiences
- Focus on constructive criticism
- Report unacceptable behavior to maintainers

---

## Getting Started

### Prerequisites

- Go 1.21 or higher
- Git
- Make
- golangci-lint

### Setup Development Environment

```bash
# Clone the repository
git clone https://github.com/abhipray-cpu/morpheus.git
cd morpheus

# Install development tools
make install-tools

# Setup project
make setup

# Run tests to verify setup
make test
```

---

## Development Workflow

### 1. Create a Feature Branch

```bash
# Update main branch
git checkout main
git pull origin main

# Create feature branch
git checkout -b feature/your-feature-name
# Or for bugfixes
git checkout -b fix/your-bugfix-name
```

### 2. Make Changes

Follow the coding standards (see below).

### 3. Run Quality Checks

```bash
# Format code
make fmt

# Run linter
make lint

# Run tests with coverage
make test-coverage

# Run with race detector
make test-race

# Full validation
make validate
```

### 4. Commit Changes

```bash
git add .
git commit -m "type: description of changes"
```

See [Commit Guidelines](#commit-guidelines) for format.

### 5. Push and Create Pull Request

```bash
git push origin feature/your-feature-name
```

Then open a pull request on GitHub.

---

## Coding Standards

### Package Structure

```
pkg/
├── adapter/           # External adapter implementations
│   ├── cache/
│   ├── queue/
│   ├── transformer/
│   └── error/
├── domain/           # Domain logic (core business logic)
│   ├── entity/       # Domain entities
│   ├── port/         # Interfaces (contracts)
│   └── valueobject/  # Value objects
└── service/          # Application services
```

### Code Style

#### Naming Conventions

```go
// Interfaces end with lowercase "port" or specific names
type CachePort interface { ... }

// Adapters have descriptive names
type MemoryCache struct { ... }
type RedisCache struct { ... }

// Variables use camelCase
var maxRetries = 3
var requestTimeout time.Duration

// Constants use UPPER_SNAKE_CASE
const DefaultBufferSize = 1024
```

#### Comments

```go
// Exported functions must have comments
// GetUser retrieves a user by ID from the cache
func (c *MemoryCache) GetUser(id string) (*User, error) {
    // ...
}

// Unexported functions can have shorter comments
// calculateHash computes the MD5 hash of the input
func calculateHash(input []byte) string {
    // ...
}
```

#### Error Handling

```go
// Always handle errors explicitly
if err != nil {
    return fmt.Errorf("operation failed: %w", err)
}

// Use wrapped errors for context
return errorpkg.NewRetryableError(err)
```

#### Context Usage

```go
// Always pass context as first parameter
func (s *Service) Process(ctx context.Context, data interface{}) error {
    // Use context for cancellation and timeouts
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
        // Process
    }
}
```

### Import Grouping

```go
import (
    // Standard library
    "context"
    "fmt"
    "time"
    
    // External packages
    "github.com/some/external/package"
    
    // Internal packages
    "github.com/abhipray-cpu/morpheus/pkg/domain/entity"
)
```

### Interface Design

```go
// Keep interfaces small and focused
type Cache interface {
    Get(ctx context.Context, key string) (interface{}, error)
    Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
}

// Use composition over inheritance
type EnrichedCache interface {
    Cache
    Flush(ctx context.Context) error
}
```

---

## Testing

### Test Structure

```go
package entity

import "testing"

// Test functions follow pattern: Test<Function><Scenario>
func TestNewJob_WithValidInput_CreatesJob(t *testing.T) {
    // Arrange
    id := "job-1"
    priority := PriorityHigh
    payload := map[string]interface{}{"data": "test"}
    
    // Act
    job := NewJob(id, priority, payload)
    
    // Assert
    if job.ID() != id {
        t.Errorf("expected ID %s, got %s", id, job.ID())
    }
}

func TestNewJob_WithEmptyID_ReturnsError(t *testing.T) {
    // Arrange
    id := ""
    
    // Act
    job, err := NewJob(id, PriorityHigh, nil)
    
    // Assert
    if err == nil {
        t.Error("expected error for empty ID, got nil")
    }
    if job != nil {
        t.Error("expected nil job when error occurs")
    }
}
```

### Running Tests

```bash
# Run all tests
make test

# Run specific test
go test -run TestNewJob -v ./pkg/domain/entity

# With coverage
make test-coverage

# With race detector
make test-race

# Benchmarks
make bench
```

### Test Coverage

- Aim for minimum 80% code coverage
- Critical paths should have 95%+ coverage
- Run `make test-coverage` to check current coverage

---

## Commit Guidelines

### Commit Message Format

```
type: subject

body

footer
```

### Types

- `feat:` A new feature
- `fix:` A bug fix
- `docs:` Documentation changes
- `style:` Code style changes (formatting, semicolons, etc.)
- `refactor:` Code refactoring without feature/fix
- `perf:` Performance improvements
- `test:` Adding or updating tests
- `chore:` Maintenance, dependencies, etc.

### Examples

```bash
# Feature
git commit -m "feat: add circuit breaker adapter"

# Bugfix
git commit -m "fix: prevent cache stampede in multi-level cache"

# Documentation
git commit -m "docs: update architecture guide with new patterns"

# With body
git commit -m "feat: add Redis queue adapter

Implement Redis-based queue with support for:
- Priority queues
- Automatic retries
- Dead letter queue

Fixes #123"
```

---

## Pull Request Process

### Before Submitting

1. ✅ All tests pass: `make test`
2. ✅ No race conditions: `make test-race`
3. ✅ Code quality checks pass: `make lint`
4. ✅ Code is formatted: `make fmt`
5. ✅ Coverage maintained or improved
6. ✅ Documentation updated
7. ✅ Commit messages follow guidelines

### PR Description Template

```markdown
## Description
Brief description of changes.

## Type
- [ ] Feature
- [ ] Bug fix
- [ ] Documentation
- [ ] Performance improvement

## Related Issues
Closes #123

## Changes
- Change 1
- Change 2
- Change 3

## Testing
- [x] Unit tests added
- [x] Integration tests updated
- [x] Manual testing completed

## Checklist
- [x] Code follows style guidelines
- [x] Self-review completed
- [x] Comments added for complex logic
- [x] Documentation updated
- [x] Tests pass locally
- [x] No new warnings generated
```

### Review Process

- Maintainers will review within 3-5 business days
- At least one approval required
- All conversations must be resolved
- CI checks must pass

---

## Issue Reporting

### Bug Reports

Include:

```markdown
## Description
Clear description of the bug.

## Steps to Reproduce
1. Step 1
2. Step 2
3. Step 3

## Expected Behavior
What should happen.

## Actual Behavior
What actually happens.

## Environment
- Go version
- OS
- Morpheus version
- Minimal code example

## Logs/Screenshots
Any relevant output or images.
```

### Feature Requests

Include:

```markdown
## Description
Clear description of the feature.

## Use Case
Why is this needed?

## Proposed Solution
How should it work?

## Alternatives Considered
Other approaches?

## Additional Context
Any other information.
```

---

## Documentation

### Update Documentation

When submitting code changes, update documentation:

1. **Code Comments**: Update if behavior changes
2. **Examples**: Add/update `examples/` if new functionality
3. **Guides**: Update `docs/` if new patterns
4. **API Docs**: Use `make docs` to regenerate

### Adding New Examples

```
examples/XX_feature_name/
├── main.go           # Example code
├── config.yaml       # Configuration file
└── README.md         # Brief description (if needed)
```

---

## Maintainer Guide

### For Maintainers Only

#### Merging PRs

```bash
# Update local main
git checkout main
git pull origin main

# Merge PR (use squash for clarity)
git merge --squash feature/branch
git commit -m "feat: descriptive message"
git push origin main
```

#### Releasing

```bash
# Tag release
git tag -a v1.2.3 -m "Release version 1.2.3"
git push origin v1.2.3

# Update CHANGELOG
# Update version in docs
```

#### Responding to Issues

- Acknowledge within 48 hours
- Provide feedback or request clarification
- Label appropriately (bug, feature, documentation, etc.)
- Close stale issues after 30 days of inactivity

---

## Resources

- **GitHub**: https://github.com/abhipray-cpu/morpheus
- **Documentation**: https://github.com/abhipray-cpu/morpheus/tree/main/docs
- **Examples**: https://github.com/abhipray-cpu/morpheus/tree/main/examples
- **Issues**: https://github.com/abhipray-cpu/morpheus/issues

---

## Questions?

- Open a discussion on GitHub
- Email: maintainers@morpheus.dev
- Check existing issues first

---

## Thank You!

We appreciate your contribution to making Morpheus better for everyone. Happy coding! 🎉
