package client

import (
	"lginx/pkg/harness/middleware"
	"lginx/pkg/harness/state"
)

// attachTurnUserFilesToState copies the latest user message file refs into state for ViewImageMiddleware.
func attachTurnUserFilesToState(st *state.State, threadMsgs []Message) {
	if st == nil || len(threadMsgs) == 0 {
		return
	}
	last := threadMsgs[len(threadMsgs)-1]
	if last.Role != "user" || len(last.Files) == 0 {
		return
	}
	if st.Extra == nil {
		st.Extra = make(map[string]interface{})
	}
	cp := append([]string(nil), last.Files...)
	st.Extra[middleware.ExtraKeyTurnUserFiles] = cp
}
