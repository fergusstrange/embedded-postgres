package embeddedpostgres

import (
	"errors"
	"fmt"
	"os"

	"github.com/fergusstrange/embedded-postgres/v2/internal/supervisor"
)

var errSupervisorProcess = errors.New("supervisor process cannot start PostgreSQL: call SuperviseIfRequested first in main")

func supervisorRequested() bool {
	return len(os.Args) == 2 && (os.Args[1] == "__command" || os.Args[1] == "__supervise")
}

// SuperviseIfRequested lets an application act as its own supervisor. Call it
// first in main and pass the os.Executable path to Config.Supervisor. When the
// library re-executes that path as a supervisor, this serves the request and
// exits the process; otherwise it returns immediately. Package init functions
// also run in the supervisor and must not write to stdout or stderr.
func SuperviseIfRequested() {
	if !supervisorRequested() {
		return
	}
	run := supervisor.Run
	if os.Args[1] == "__command" {
		run = supervisor.RunCommand
	}
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}
