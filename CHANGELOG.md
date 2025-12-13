# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2025-12-13

### Added
- Initial release
- URL shortening service with Redis backend
- JWT authentication (optional)
- Swagger API documentation
- Docker support with hot reload
- Performance benchmarks (Chi vs Gin comparison)
- Comprehensive test coverage (>90%)
- Makefile for common tasks
- Pre-commit hooks for quality checks

### Changed
- Migrated from Chi v5.2.3 to Gin v1.11.0 for better performance

### Technical Details
- Go 1.25.5
- Gin v1.11.0
- Redis v9.17.2
- JWT v5.3.0

[Unreleased]: https://github.com/theeradon/monday-shortener/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/theeradon/monday-shortener/releases/tag/v0.1.0
