package lexlegis_test

import "testing"

// HK-7. The second connection that commits is in dbtest/reset_limits_test.go.
func TestResetLimits(t *testing.T) {
	r := runFixture(t, "reset_limits")
	r.exit(t, 0)
	r.passed(t, "leftovers")
	guideStates(t, "doc/guide/reset.md",
		"https://github.com/quodlex/lexlegis-spec/blob/main/doc/spec/lexlegis.md#reset",
		"The core resets nothing outside the new law value that the factory gives. Hook code does all other reset. A factory that shares a pointer, map or variable shares its state.",
		"Hooks run for every run, also in shrinking and replay, so a slow hook costs more.",
		"`AfterRun` runs after a failed `BeforeRun`. It must cope with a `BeforeRun` that stopped part way.",
		"A typed nil pointer returned as `error` is a non-nil error, so it is a hook failure.",
		// The documented limits and their exit codes.
		"Plain `go test` cannot stop other laws after a hook failure. It also cannot exit with code 2. It exits with code 1.",
		"ends the process. The library then cannot call `AfterRun`. Under the command the exit code is 2.",
		"A `t.Error` mark in a hook on a test that was already failed is not detected.", "the command can exit with 1 and not 2",
		// The undetected cases and the configuration error.
		"declares a hook and does not call the embedded one",
		"the same hook name at different depths",
		"A hook name is misspelled.",
		"A field of a function type has a hook name",
		"Two embedded hooks at the same depth are a configuration error",
		"A hook must report a problem by its returned error. A hook must not use the outer `*testing.T`. A `t.Error` in a hook is a hook failure, but not if the test was already failed. `FailNow` and `SkipNow` in a hook are unsupported.",
		"A hook must not depend on the goroutine of another part of the run.",
		"A hook that blocks is not stopped by the library. The `go test` time limit ends the process.",
		"Hooks can destroy data. The library does not check which database a hook uses. Use a disposable database.",
		"A hook error can hold application data or credentials. The library shows its text as the application wrote it, for example in CI logs. Do not put secrets in a hook error.",
		"Under plain `go test`, other laws continue after a hook failure. Under the command, laws that already run in parallel also continue.",
		// Each table row.
		"| Sent HTTP requests, email, jobs on a queue | Replace the client or queue with a fake, or clear it in a hook |",
		"| Package variables, singletons, environment variables | Restore them in a hook |",
		"| In-process caches and external caches | Create a new one or clear it in a hook |",
		"| Files | Delete or recreate them in a hook |",
		"| Goroutines, timers and background workers",
		"Stop them and wait for them in `AfterRun` |",
		"| Writes that the application commits, or that use another connection | Use another isolation method.",
		"| Statements that commit implicitly, and sequences that a rollback does not return",
		"| The real clock and the random numbers of the application | Inject a clock and a random source |",
		"| Anything after a process ends: unrecovered panic in an application goroutine, `os.Exit`, `log.Fatal`, test time limit, kill | Clean the state in `BeforeRun` |",
	)
}
