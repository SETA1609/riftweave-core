### BE_S32_09_plan-executor `execute` runs a plan: waves in parallel, results in plan order (backend)
- Added: the `execute` command and `plan.Run`: waves on up to 8 goroutines, `$ref` results passed on, failed steps skip what needs them, and a 30 s and 1 MiB limit.
