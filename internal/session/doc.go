// Package session runs the interactive SSH sessions of the UI: it dials a chain, opens the
// shell, forwards output to the frontend with batching and flow control, and turns SSH
// questions (passwords, host keys, MFA) into prompts the user answers in a dialog.
//
// It knows nothing about Wails: events leave through the Emitter interface. The connection
// itself is made by internal/sshchain; other features that need the SSH connection of a
// session (the file panel) ask the Manager for its client.
package session
