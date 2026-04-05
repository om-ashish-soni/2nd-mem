# secondmem Documentation

Welcome to the comprehensive documentation for secondmem, the markdown-native agent memory CLI tool.

## 📚 Documentation Overview

This documentation is organized following the [Divio documentation system](https://documentation.divio.com/), which categorizes documentation into four types:

- **Tutorials**: Step-by-step guides for beginners
- **How-to guides**: Practical solutions to specific problems
- **Reference**: Technical descriptions of commands and APIs
- **Explanation**: Background information about how and why things work

## 📖 Documentation Structure

| Document | Type | Purpose |
|----------|------|---------|
| [Quick Start: GitHub Copilot](quick-start-copilot.md) | Tutorial | Get up and running with Copilot in 5 minutes |
| [Installation](installation.md) | Tutorial | Get secondmem up and running on your system |
| [Getting Started](getting-started.md) | Tutorial | First steps from zero to your first query |
| [Usage Guide](usage-guide.md) | How-to | Advanced usage patterns and best practices |
| [API Reference](api-reference.md) | Reference | Complete command reference with all options |
| [Architecture](architecture.md) | Explanation | How secondmem works under the hood |
| [Troubleshooting](troubleshooting.md) | How-to | Common issues and their solutions |

## 🚀 Quick Start

If you're new to secondmem:

1. Start with [Quick Start: GitHub Copilot](quick-start-copilot.md) — the fastest way to get running
2. Follow [Getting Started](getting-started.md) for a full tutorial
3. Explore [Usage Guide](usage-guide.md) for advanced features

## 📂 Repository Structure

```
secondmem/
├── README.md              # Product overview and quick start
├── docs/                  # Detailed user documentation (this directory)
│   ├── README.md         # This file
│   ├── installation.md   # Installation guide
│   ├── getting-started.md # Tutorial
│   ├── usage-guide.md    # Advanced usage
│   ├── api-reference.md  # Command reference
│   ├── architecture.md   # Technical explanation
│   └── troubleshooting.md # Problem solutions
├── doc/                   # Internal technical documentation
│   └── secondmem-cli-feature-doc.md
├── examples/              # Sample files and use cases
└── [source code]/
```

## 🎯 Key Concepts

Before diving in, familiarize yourself with these core concepts:

- **Knowledge Base**: Your personal markdown-native database stored in `~/.secondmem/knowledge/` (on Windows: `C:\Users\<username>\.secondmem\knowledge\`)
- **Agent Constitution**: The `skill.md` file that defines how the AI agent behaves
- **Hierarchy Navigation**: How queries work by traversing `hierarchy.md` files
- **Rebalance**: Automatic maintenance that keeps your knowledge base organized

## 🆘 Getting Help

- **Bug reports**: [GitHub Issues](https://github.com/your-org/secondmem/issues)
- **Discussions**: [GitHub Discussions](https://github.com/your-org/secondmem/discussions)
- **Contributing**: See [CONTRIBUTING.md](../CONTRIBUTING.md) (when created)

## 📋 Documentation Standards

All documentation follows these standards:

- **Format**: Markdown (.md) for readability and GitHub compatibility
- **Style**: Clear, concise, scannable with headers and examples
- **Audience**: End users first, developers second
- **Updates**: Documentation is updated with each feature release

---

*This documentation is maintained alongside the codebase. If you find errors or have suggestions, please [open an issue](https://github.com/your-org/secondmem/issues).*