---
name: spor-create
description: Create a named, reusable Spor workflow from a goal and examples when the user requests a new Codex skill.
---

Treat the first skill name as the proposed entry point and the rest of the
request as its purpose. Use `spor skills list --scope effective` to check for
overlap. If a name is taken, explain the overlap and offer an improvement.
For an idea without a creation request, stay in discussion.

Define a triggering request, a nearby request that should go elsewhere,
and an observable success case. Choose a short lowercase hyphenated name
under 64 characters. Refer to other skills by their literal dollar-prefixed
names. Use the skill: prefix for ambiguous single-word references and brace
shell variables. Use `spor context --help` for available actions.
Write one self-contained Markdown file in a private temporary directory.
Use this exact header shape and a plain one-line description starting with
a letter. Avoid colons, hash signs and quotes in the description.

```md
---
name: spor-example
description: Describe the specific task and when to use this workflow.
---

Give the agent the decisions, inputs and checks unique to this task.
```

Keep project rules in standards. Reference existing actions, preserve user
permissions and give the agent ownership of relevant tests and docs. For project
entries resolve `--action implement` and `--action test`. Follow “Change a
skill” in `.engineering/workflow.md` to preview, exercise and install it. Show a copyable invocation with the actual name.
