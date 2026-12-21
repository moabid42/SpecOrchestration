---
name: spor-explain
description: Explain a Spor project's behavior in plain language, then trace the implementation and optionally save illustrated Markdown documentation.
---

Run `spor context --action explain --path PATH` on the relevant components.
Read just enough source, tests and local decisions to answer the question.
Follow the checklist. Begin with a short everyday explanation and one
input/output example. Then walk through the technical details with links
to files and symbols. Define unfamiliar terms, show a failure or edge case
and distinguish current behavior from ideas.

Answer in chat for a question alone. When the user wants a written guide,
read the workflow and resolve `--action docs` for the target. Update the
most relevant page or create `docs/<topic>.md`. Add a fenced Mermaid
flowchart or sequence diagram when it clarifies the flow. Use stable node
IDs, quoted labels and a prose summary. Check every arrow against the code,
verify relative links and examples, render with existing tooling if available,
and run `spor verify .`. Report the file and any unverified details.
