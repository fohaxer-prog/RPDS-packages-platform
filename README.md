# Platform Package

## Purpose

packages/platform contains shared cross-cutting utilities such as config, security middleware, tenant handling, and API helpers.

## Rules

1. Keep dependencies light.
2. Keep helpers domain-neutral.
3. Do not move domain business logic into platform.

## Tests

```powershell
go test ./packages/platform/...
```

## Migration Parity Reference

Shared migration status and legacy parity checklist live in `../../docs/LEGACY_PARITY_MATRIX.md`.
