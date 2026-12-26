package dbx

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Compose runs SQL by starting a mysql client through docker compose exec.
// The cost of starting a process and an exec each time is what causes the wait "proportional to the
// number of scenes" in the original observation, so do not keep a driver connection open instead.
type Compose struct {
	Project string
	Env     []string
}

func (c Compose) cmd(args ...string) *exec.Cmd {
	base := []string{"compose", "-p", c.Project}
	cmd := exec.Command("docker", append(base, args...)...)
	cmd.Env = append(cmd.Environ(), c.Env...)
	return cmd
}

func (c Compose) Up() error {
	out, err := c.cmd("up", "-d", "--wait").CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose up: %v: %s", err, out)
	}
	return nil
}

func (c Compose) Down() error {
	out, err := c.cmd("down", "-v").CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose down: %v: %s", err, out)
	}
	return nil
}

// Exec runs sql in a single mysql client invocation and returns its output.
func (c Compose) Exec(db, sql string) (string, error) {
	args := []string{"exec", "-T", "mysql", "mysql", "-uroot", "-plab", "-N", "-B"}
	if db != "" {
		args = append(args, db)
	}
	cmd := c.cmd(args...)
	cmd.Stdin = strings.NewReader(sql)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("mysql: %v: %s", err, filterWarn(stderr.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

func filterWarn(s string) string {
	var keep []string
	for _, l := range strings.Split(s, "\n") {
		if !strings.Contains(l, "Using a password") && l != "" {
			keep = append(keep, l)
		}
	}
	return strings.Join(keep, "\n")
}
