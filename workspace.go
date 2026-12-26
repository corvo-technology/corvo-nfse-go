package corvonfse

import (
	"context"
	"strings"
)

// workspaceHeader names the workspace a request is about (contract 0.7.0).
const workspaceHeader = "Corvo-Workspace"

type workspaceContextKey struct{}

// workspaceChoice is what a context or a client says about the workspace. The
// zero value says nothing; with set, id must not be blank, except when a context
// asks for the key's workspace (keyOwn).
type workspaceChoice struct {
	id     string
	set    bool
	keyOwn bool
}

// ContextWithWorkspace returns a copy of ctx that makes every call made with it
// use the workspace id, in the Corvo-Workspace header. It takes precedence over
// Options.WorkspaceID and Client.WithWorkspace.
//
// The id must not be empty or only spaces: a call made with such a context
// sends no request and returns a *CorvoError with Status 0 and code
// "validation_error", so that an unfilled variable never acts on another
// workspace. To go back to the workspace of the API key, use
// ContextWithoutWorkspace.
//
// The header is never sent by Workspaces, Plans and Health: the API does not
// accept it there.
func ContextWithWorkspace(ctx context.Context, id string) context.Context {
	return withWorkspaceChoice(ctx, workspaceChoice{id: id, set: true})
}

// ContextWithoutWorkspace returns a copy of ctx whose calls send no
// Corvo-Workspace header, and so use the workspace of the API key even on a
// client bound to another.
func ContextWithoutWorkspace(ctx context.Context) context.Context {
	return withWorkspaceChoice(ctx, workspaceChoice{keyOwn: true})
}

func withWorkspaceChoice(ctx context.Context, choice workspaceChoice) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, workspaceContextKey{}, choice)
}

// WithWorkspace returns a new Client whose calls use the workspace id. It shares
// the API key and the *http.Client (and so the connection pool) with c, which is
// not changed; it is cheap enough to create per request. It must be called on a
// Client built by NewClient.
//
// The id must not be empty or only spaces: the calls of such a client send no
// request and return a *CorvoError with Status 0 and code "validation_error"
// (Workspaces, Plans and Health, which never send the header, are not
// affected). To go back to the workspace of the API key, use WithoutWorkspace.
func (c *Client) WithWorkspace(id string) *Client {
	return c.withWorkspaceChoice(workspaceChoice{id: id, set: true})
}

// WithoutWorkspace returns a new Client whose calls send no Corvo-Workspace
// header, and so use the workspace of the API key. c is not changed.
func (c *Client) WithoutWorkspace() *Client {
	return c.withWorkspaceChoice(workspaceChoice{})
}

func (c *Client) withWorkspaceChoice(choice workspaceChoice) *Client {
	transport := *c.transport
	transport.workspace = choice
	return newClient(&transport)
}

// workspaceFor returns the Corvo-Workspace value of a request, "" for none. The
// value of the context wins over the client's. A workspace that was asked for
// with a blank id is an error.
func (t *Transport) workspaceFor(ctx context.Context, path string) (string, *CorvoError) {
	if !acceptsWorkspace(path) {
		return "", nil
	}
	choice := t.workspace
	if fromContext, ok := ctx.Value(workspaceContextKey{}).(workspaceChoice); ok {
		choice = fromContext
	}
	if !choice.set {
		return "", nil
	}
	if strings.TrimSpace(choice.id) == "" {
		return "", &CorvoError{
			Status:  0,
			Code:    "validation_error",
			Message: "Workspace id is empty; to use the workspace of the API key, call WithoutWorkspace or ContextWithoutWorkspace",
		}
	}
	return choice.id, nil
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
