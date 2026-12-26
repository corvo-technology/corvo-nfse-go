package corvonfse

import (
	"context"
	"strings"
)

// workspaceHeader names the workspace a request is about (contract 0.7.0).
const workspaceHeader = "Corvo-Workspace"

type workspaceContextKey struct{}

// ContextWithWorkspace returns a copy of ctx that makes every call made with it
// use the workspace id, in the Corvo-Workspace header. It takes precedence over
// Options.WorkspaceID and Client.WithWorkspace. An empty id sends no header, so
// the call uses the workspace of the API key even on a client bound to another.
//
// The header is never sent by Workspaces, Plans and Health: the API does not
// accept it there.
func ContextWithWorkspace(ctx context.Context, id string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, workspaceContextKey{}, id)
}

// WithWorkspace returns a new Client whose calls use the workspace id. It shares
// the API key and the *http.Client (and so the connection pool) with c, which is
// not changed; it is cheap enough to create per request. An empty id returns a
// client that sends no header. It must be called on a Client built by NewClient.
func (c *Client) WithWorkspace(id string) *Client {
	transport := *c.transport
	transport.workspaceID = id
	return newClient(&transport)
}

// workspaceFor returns the Corvo-Workspace value of a request, "" for none. The
// value of the context wins over the client's.
func (t *Transport) workspaceFor(ctx context.Context, path string) string {
	if !acceptsWorkspace(path) {
		return ""
	}
	if id, ok := ctx.Value(workspaceContextKey{}).(string); ok {
		return id
	}
	return t.workspaceID
}

// acceptsWorkspace reports whether the contract lists the Corvo-Workspace header
// on the route: every one but /workspaces*, /plans* and /health*.
func acceptsWorkspace(path string) bool {
	for _, root := range []string{"/workspaces", "/plans", "/health"} {
		if path == root || strings.HasPrefix(path, root+"/") {
			return false
		}
	}
	return true
}
