---
paths:
  - "docs/**/*.md"
---

# Project documentation rules

When editing project documentation:

- Keep implemented, planned, and future capabilities clearly distinct. This repository is pre-alpha; a design document does not mean a feature exists.
- Read the relevant architecture overview, project-context documents, roadmap, and accepted ADRs before making related changes.
- Treat accepted ADRs as recorded decisions. If an accepted decision must change, explain the trade-off and add a superseding ADR rather than silently rewriting history.
- Preserve the local-first Go modular-monolith direction unless an explicit architectural decision changes it.
- Keep agent instruction support specific to product, client surface, and version. Verify official documentation before changing compatibility claims.
- Distinguish documentation-derived support, fixture validation, and runtime verification.
- Keep guidance concise and avoid copying the full shared instruction baseline into documentation.
- Check relative links and keep architecture diagrams consistent with the written design.
- Do not mark a roadmap item complete merely because documentation has been added.
