package privilege

import (
	"fmt"
	"os/exec"
	"strings"
)

// RunPrivileged executes a shell script with administrator privileges via osascript.
// All commands are batched into a single osascript call to minimize auth prompts.
func RunPrivileged(script string) (string, error) {
	escaped := strings.ReplaceAll(script, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)

	appleScript := fmt.Sprintf(`do shell script "%s" with administrator privileges`, escaped)
	out, err := exec.Command("osascript", "-e", appleScript).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("privileged exec failed: %w: %s", err, string(out))
	}
	return strings.TrimSpace(string(out)), nil
}

// Run executes a command without privilege escalation.
func Run(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("exec %s failed: %w: %s", name, err, string(out))
	}
	return strings.TrimSpace(string(out)), nil
}
