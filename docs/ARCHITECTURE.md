# Platform Package Architecture

## Purpose

Owns shared cross-cutting helpers and middleware.

## Responsibilities

1. Keep domain behavior local to this module.
2. Publish stable interfaces consumed by clients or other modules via contracts.
3. Keep implementation replaceable without cross-module coupling.

## Boundary Rules

1. No direct imports from other service modules.
2. Shared contracts only from packages/contracts.
3. Shared cross-cutting helpers only from packages/platform.

## Test Gate

Run module tests before integration:

`powershell
go test ./packages/platform/...
`
"@;

   = @"
# Platform Package Flows

## Main Flow

1. Request enters module boundary.
2. Handler validates input and tenant/security context.
3. Service executes domain use-case.
4. Repository performs data access.
5. Module returns stable JSON contract.

## Quality Flow

1. Run module tests.
2. Verify boundary checks.
3. Validate contracts remain backward compatible.
