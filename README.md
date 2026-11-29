# Merodi

A Markdown-based static site generator built with Go. Write pages in Markdown, style them with Jinja2 templates, extend it with Lua plugins, and build a ready-to-publish website.

## Installation

```bash
make           # Build Merodi
make install   # Install Merodi
make uninstall # Remove the installed binary
```

## Quick Start

```bash
merodi init my-site
cd my-site
merodi build
```

## Documentation

The documentation website is built with Merodi. You can find its Markdown source files in `docs/md/`.

```bash
make docs
make docs-release
make docs-clean
```

## Status

Merodi is under active development and is currently pre-1.0.0. Features and configuration may change.
