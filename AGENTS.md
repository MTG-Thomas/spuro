# Agent instructions

Spuro is a read-only preservation-risk scanner. Inspect state before edits and
preserve unrelated work. Never introduce repository mutation into scanning or
plugins. Invoke Git with argv, use machine-readable formats, and keep native
observations separate from plugin assertions and synthesized findings.

Use signed branches and ready-for-review PRs for changes; no direct main pushes.
Sign commits. Before publishing run `make check build`; verify exact signatures.
Changes to safety, reachability, equivalence, discovery, or parsing require fixture
coverage. Never publish real estate reports or machine-specific private evidence.
Keep README concise, current maturity in docs/maturity.md, and gaps in docs/roadmap.md.

Licensing is AGPL-3.0-only. Do not infer licensing from reference repositories or
change it without an explicit owner instruction.

## Secrets

The local ggshield secret gate was retired on 2026-12-02 by owner decision.
This repository has no CI secret scan; secret protection relies on GitHub secret
scanning with push protection, the external GitGuardian Security Checks pull
request check and review. Never commit credentials.
