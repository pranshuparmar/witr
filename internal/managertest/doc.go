// Package managertest holds the tests that start real services, containers and
// scheduled jobs and check the source witr gives for them. They change the
// machine they run on (a service or container of their own, removed again),
// so they only run when asked for:
//
//	WITR_TEST_MANAGERS=1 go test ./internal/managertest
//
// runs what this machine and user allow and skips the rest. CI sets
// WITR_TEST_MANAGERS=all, where a manager that is missing fails the test
// instead: nothing is skipped unnoticed.
package managertest
