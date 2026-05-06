package hooks

// ValidHooks lists all standard git hook names.
var ValidHooks = map[string]bool{
	"pre-commit":          true,
	"prepare-commit-msg":  true,
	"commit-msg":          true,
	"post-commit":         true,
	"pre-rebase":          true,
	"post-checkout":       true,
	"post-merge":          true,
	"pre-push":            true,
	"pre-receive":         true,
	"update":              true,
	"post-receive":        true,
	"post-update":         true,
	"pre-auto-gc":         true,
	"post-rewrite":        true,
}

// Config is stored in .daisygit/<hook-name>.yaml and committed to the repo.
type Config struct {
	Steps []Step `yaml:"steps"`
}

// Step is a single shell command to execute inside a hook.
type Step struct {
	Run string `yaml:"run"`
}
