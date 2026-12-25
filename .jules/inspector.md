## 2026-10-09 - Injection numbers went through float64
**Finding:** `loadInjectionData` decoded bare JSON numbers as float64, so `12345678901` was typed as `1.2345678901e+10` and `1.50` as `1.5`.
**Learning:** Any value that is typed onto a host screen must keep the digits as written; decode with `UseNumber`, never via float64.
**Prevention:** Keep `TestLoadInjectionDataKeepsNumbersAsWritten` passing; check other JSON ingest paths that feed `Text`.

## 2026-12-04 - The input-file replay had no test and dropped lines silently
**Finding:** `loadInputFile` rejected the shipped `exampleInputFile.txt` outright (`ControlKey.TAB, true` kept its second argument) and, before that, silently skipped every `wait.forText` check because it split the line on commas inside `new Position(row, column)`.
**Learning:** The `InputFilePath` DSL path is reached only through `workflow_inputfile.json`, bypasses `workflow.Validate`, and logs parse failures only under `-verbose`; a change elsewhere (the `controlKeyStepType` rewrite) broke it with every test green.
**Prevention:** `TestLoadInputFileKeepsTheExampleFilesTextChecks` loads the shipped example; extend it when the DSL grows rather than writing a synthetic string the parser was written against.

## 2026-12-11 - A load test with no -runtime ran nothing and exited 0
**Finding:** `-concurrent 5` without `-runtime` took the load-test branch, where `runConcurrentWorkflows` printed a warning and returned; `main` then reported "No errors encountered" and exited 0 having started no workflow.
**Learning:** A guard that warns and returns inside a runner is invisible to the exit code; anything a CI job can misconfigure has to end in a non-zero status, not a log line.
**Prevention:** `TestALoadTestWithoutARuntimeIsAUsageError`; check new usage guards against the documented exit codes in `printCLIHelp`.

## 2026-12-18 - /kill signalled any pid, not just runs
**Finding:** `killProcessHandler` rejected pids <= 0 and its own pid but then signalled whatever pid it was given; under AUTH_MODE=none that let any caller stop an unrelated process. The MCP `stop_load_test` already required a published metrics file.
**Learning:** Two paths that stop a process had different guards; the older dashboard one was never brought up to the MCP one.
**Prevention:** `TestKillProcessHandlerRefusesAPIDThatIsNotARun`; any new signal-sending path must require `runstore.Read` for the pid.

## 2026-12-25 - A workflow that failed before its first step was reported as completed
**Finding:** An unwritable `OutputFilePath` or a missing `InputFilePath` returned from `runWorkflowWithEmulator` after the started count but before the failed one, so the run exited 0 and a load test printed "all green".
**Learning:** `runConcurrentWorkflows` infers completions as started minus failed, so any path that leaves a workflow uncounted is reported as a success, not as a gap.
**Prevention:** Every return after `totalWorkflowsStarted` is incremented must also count an outcome; `TestAWorkflowThatCannotBeSetUpCountsAsFailed` covers the setup ones.
