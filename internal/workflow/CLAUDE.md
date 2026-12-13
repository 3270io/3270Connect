# internal/workflow

Scoped guidance; it adds to the root `CLAUDE.md` and never contradicts it.

## Workflow Config Format

A step's keys are `Type`, `Coordinates` and `Text`. They are **not** `Action`,
`Row`/`Column` at the top level, `Value`, or `FilePath`: a workflow written
with those does not run. Coordinates are **1-based**. `docs/workflow.md` and `Validate` in `internal/workflow` are
authoritative; regenerate this block from `describe_workflow_schema` rather
than editing it by hand.

```json
{
  "Host": "mainframe.host",
  "Port": 3270,
  "CodePage": "cp037",
  "Model": "2",
  "TLS": false,
  "OutputFilePath": "output.html",
  "EveryStepDelay": { "Min": 0.1, "Max": 0.3 },
  "WaitForField": true,
  "Steps": [
    { "Type": "Connect" },
    { "Type": "FillString", "Coordinates": { "Row": 10, "Column": 20, "Length": 8 }, "Text": "{{username}}" },
    { "Type": "PressEnter" },
    { "Type": "CheckValue", "Coordinates": { "Row": 24, "Column": 1, "Length": 5 }, "Text": "READY" },
    { "Type": "AsciiScreenGrab" },
    { "Type": "Disconnect" }
  ]
}
```

`AsciiScreenGrab` writes to the workflow's top-level `OutputFilePath`, which is
required whenever any step uses it.

The keyboard is the whole 3270 one: `PressEnter`, `PressTab`, `PressPF1`..`24`,
`PressPA1`..`3`, `PressClear`, `PressReset`, `PressHome`, `PressBackTab`,
`PressNewline`, `PressEraseEOF`, `PressEraseInput`, `PressSysReq`, `PressAttn`.
`internal/workflow.PressKeys` maps each to its emulator action; add a key
there and to `StepTypes` together, which a test enforces.

