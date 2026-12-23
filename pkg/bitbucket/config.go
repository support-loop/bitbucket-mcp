// Package bitbucket implements a framework-free client for the Bitbucket Cloud REST API.
package bitbucket

// Config is the client's own configuration. config.Module maps it from the
// application config; consumers resolve the values once when building a client.
type Config struct {
	Token   string
	BaseURL string // empty -> the Bitbucket Cloud API base URL
}
