---
epic:
parent:
status: To do
priority: 2
blocked by:
  - "[[0028 - Expose layout strategies for visual comparison]]"
kind: Task
mode: HITL
tier: low
---

# Sub-tasks

<!-- live the following block unchanged -->
```base
summaries: {}
filters:
  and:
    - parent == [this.file]
formulas:
  is_blocked: |-
    note["blocked by"].reduce(
      value.asFile().properties.status != 'Done' || acc,
      false
    )
  progress_icon: |-
    if(status == "Done",
      icon('square-check-big'),
      if(formula.is_blocked,
        icon('construction'), 
        icon('square')
      )
    )
  progress_sort: |-
    if(status == "Done", 
      20, 
      if(formula.is_blocked, 
        10, 
        if(status == 'In progress', 
          5, 
          0)))
  progress_string: |-
    if(status == "Done", 
      "Done", 
      if(formula.is_blocked, 
        "On hold",
        "Ready"))
  priority: if(priority, icon('tally-' + priority), null)
properties:
  note.status:
    displayName: status
  file.name:
    displayName: task
  formula.progress_icon:
    displayName: " "
  formula.progress_string:
    displayName: Tasks that are
views:
  - type: table
    name: Таблиця
    groupBy:
      property: formula.progress_string
      direction: DESC
    order:
      - formula.progress_icon
      - file.name
      - formula.priority
      - status
      - blocked by
      - epic
    sort:
      - property: formula.progress_sort
        direction: ASC
      - property: priority
        direction: DESC
      - property: file.basename
        direction: ASC
    summaries: {}
    columnSize:
      formula.progress_icon: -56
      note.status: 125
      note.blocked by: 332

```
<!-- end unchanged block -->

# What to build

The new layout API of [[0028 - Expose layout strategies for visual comparison|0028]] is released: the library is tagged `v1.1.3`, because the major and minor of the tag equal the format version and a library-only change goes into the patch ([[ADR-0016 - The module version follows the format version and library-only changes go into the patch|ADR-0016]]), and the CLI module depends on that tag. The patch number is used although the API breaks: the loop strategy is replaced by graph shapes, the default layout changes, and the CLI flag `--loop` becomes `--shape`. The maintainer is the only consumer and accepted this. Until the CLI depends on the new tag, it builds only inside the Go workspace.

Before tagging, prove that the library module can be packaged: tests run inside the workspace do not catch it. v1.1.0 was tagged and pushed with apostrophes in file names under `docs/`, which the Go module zip rejects, and the release was unusable. After the tag is pushed, prove that the CLI builds against it with the workspace switched off (`GOWORK=off`). Tagging and pushing are the maintainer's call, hence `HITL`.

# Acceptance criteria

- [ ] Before the tag is created, the module at the commit to be tagged is shown to package into a Go module zip, with no non-portable file names.
- [ ] The library is tagged `v1.1.3` and `Version` is still `"1.1"`.
- [ ] The CLI module depends on `v1.1.3` and builds with `GOWORK=off`.
- [ ] `just ci` passes.
