---
name: Bug report
about: Create a report to help us improve
title: '[BUG] '
labels: bug
assignees: ''
---

**Describe the bug**
A clear and concise description of what the bug is.

**To Reproduce**
Steps to reproduce the behavior:
1. Create a file with this code: '...'
2. Run command: `temporal-checker ...`
3. See error

**Expected behavior**
A clear and concise description of what you expected to happen.

**Sample Code**
```go
// Minimal reproducible example
package main

func MyWorkflow(ctx workflow.Context) error {
    // Code that demonstrates the issue
}
```

**Output**
```
Paste the output from temporal-checker here
```

**Environment:**
- OS: [e.g., macOS 14.0, Ubuntu 22.04, Windows 11]
- Go version: [e.g., 1.21.5]
- temporal-checker version: [e.g., 1.0.0]
- Installed via: [e.g., go install, homebrew, binary]

**Additional context**
Add any other context about the problem here.

**Verbose output**
If possible, include output from running with `-v` flag:
```
temporal-checker -v -path=./...
```
