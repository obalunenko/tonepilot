<!-- Sync Impact Report | Initial 1.0.0 | GX-1 scope | spec, plan, tasks, CLAUDE.md updated | Feature 001 draft -->
# TonePilot Constitution

## I. Spec Kit defines the workflow

Start each feature from develop on a dedicated NNN-slug branch. Use the pinned Claude integration and the feature-numbering hook. Preserve existing feature IDs on updates. Specification, clarifications, implementation plan, tasks and cross-artifact analysis precede implementation. Ship independently testable vertical slices. Target develop for feature PRs. Review existing branch conventions before importing into another repository.

## II. Data belongs to the user

Operate locally. Original audio and Livesets are immutable. Never commit personal audio, presets, secrets or absolute personal paths. Never publish or fetch music based on metadata. Apply hardware changes manually using a test slot. Each export must have a new destination.

## III. Contracts precede implementation

Specify versioned data contracts and compatibility checks before changing producers or consumers. Keep domain logic independent of CLI, MCP, GUI, codecs and AI. JSON Schema governs MVP file formats. Use versioned protobuf contracts before adding ConnectRPC. A common Go policy must enforce admission and independently validate the full Liveset before publication.

## IV. Evidence is reproducible

Preserve run IDs, checksums, analysis parameters, device settings and immutable revision history. Verify on identical DI and routes. Reject incomparable measurements and distinguish diagnostic reports from exportable changes. Label drafts without audio. No simulated result counts as a hardware test.

## V. Engineering gates

Use a pinned Taskfile workflow for repeatable operations. Apply the project Go quality skill, Google Go guidance, t.Cleanup and reviewed go fix before Go commits. Specify negative tests, rollback, compatibility, privacy, and relevant hardware gates in each plan. Record unavailable checks as NOT RUN with reasons. Never claim PASS without evidence.

## Governance

This file governs feature work. Record amendments with rationale, affected templates, migration impact and a Sync Impact Report. Use semantic versioning. Keep the original ratification date and update Last Amended after adoption.

**Version**: 1.0.0 | **Ratified**: 2026-12-24 | **Last Amended**: 2026-12-24
