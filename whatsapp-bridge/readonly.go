package main

import (
	"net/http"
	"os"
	"strings"
)

// readOnlyFromEnv reports whether WHATSAPP_READ_ONLY asks for a read-only
// bridge. A read-only bridge can still read chats and download media, but it
// refuses every endpoint that acts on WhatsApp as the account owner: send,
// react, mark-read and typing. This makes "read-only" a property of the
// bridge itself, not only of the client's permission rules, so a direct
// curl with the token cannot send from the account either.
func readOnlyFromEnv() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("WHATSAPP_READ_ONLY"))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// denyIfReadOnly wraps a write handler. When readOnly is true the handler is
// never called and the request gets 403.
func denyIfReadOnly(readOnly bool, h http.HandlerFunc) http.HandlerFunc {
	if !readOnly {
		return h
	}
	return func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"success":false,"message":"bridge is read-only (WHATSAPP_READ_ONLY)"}`, http.StatusForbidden)
	}
}
