package namespace

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/faisalahmedsifat/mgit/internal/errors"
)

var agentNameRegex = regexp.MustCompile(`^[a-zA-Z0-9]+(-[a-zA-Z0-9]+)*$`)

// ValidateName returns an error if the agent name is invalid.
// Rules: alphanumeric + hyphens, no leading/trailing hyphens, no consecutive hyphens.
// Length 1-40 chars.
func ValidateName(name string) error {
	if len(name) < 1 || len(name) > 40 {
		return &errors.UserError{Message: fmt.Sprintf("invalid agent name '%s' — length must be between 1 and 40 characters", name)}
	}
	if !agentNameRegex.MatchString(name) {
		return &errors.UserError{Message: fmt.Sprintf("invalid agent name '%s' — use alphanumeric and hyphens only (no consecutive, leading, or trailing hyphens)", name)}
	}
	return nil
}

// HeadRef returns the full HEAD ref path for an agent.
func HeadRef(agentName string) string {
	return fmt.Sprintf("refs/agents/%s/heads/main", agentName)
}

// Namespace returns the ref namespace root (no trailing slash).
func Namespace(agentName string) string {
	return fmt.Sprintf("refs/agents/%s", agentName)
}

// IsAgentRef returns true if a ref string is under refs/agents/.
func IsAgentRef(ref string) bool {
	return strings.HasPrefix(ref, "refs/agents/")
}

// AgentFromRef extracts the agent name from a full ref path.
func AgentFromRef(ref string) (string, error) {
	if !IsAgentRef(ref) {
		return "", fmt.Errorf("not an agent ref: %s", ref)
	}
	parts := strings.Split(strings.TrimPrefix(ref, "refs/agents/"), "/")
	if len(parts) < 1 {
		return "", fmt.Errorf("malformed agent ref: %s", ref)
	}
	return parts[0], nil
}
