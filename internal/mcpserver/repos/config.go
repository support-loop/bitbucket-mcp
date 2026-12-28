package repos

// Config is the repositories tool group's own configuration. config.Module
// maps it from the application config; the tool resolves it once in New.
type Config struct {
	// DefaultWorkspace is used when a caller omits the workspace argument.
	// Empty means callers must always pass a workspace.
	DefaultWorkspace string
}
