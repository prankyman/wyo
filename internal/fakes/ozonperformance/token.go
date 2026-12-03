package ozonperformance

import (
	"fmt"
	"net/http"
	"time"
)

// token answers the request for a token (OPA 2): «POST /api/client/token» with client_id, client_secret and grant_type
// client_credentials answers access_token, expires_in (seconds) and token_type. A client that was never set up, a secret that is not
// its own, a secret a test made refused, and a grant that is not client_credentials are refused: 401 for the credentials and 400
// for the grant (the fake's choice, not Ozon's: OPA gap 1 gives neither a status). The fake gives every request a token of its own.
func (c *call) token() {
	var in struct {
		ClientID     string `json:"client_id"`
		ClientSecret string `json:"client_secret"`
		GrantType    string `json:"grant_type"`
	}

	if !c.body(&in) {
		return
	}

	st := c.st

	switch {
	case in.GrantType != "client_credentials":
		writeError(c.w, http.StatusBadRequest, `the grant_type must be "client_credentials"`)

		return
	case st.secret == "" || in.ClientSecret != st.secret || st.refused:
		writeError(c.w, http.StatusUnauthorized, wordsCredentials)

		return
	}

	c.srv.mu.Lock()
	c.srv.tokens++
	token := fmt.Sprintf("fake-token-%d", c.srv.tokens)
	c.srv.owners[token] = in.ClientID
	c.srv.mu.Unlock()

	st.tokens[token] = st.now().Add(time.Duration(st.tokenSeconds) * time.Second)

	c.json(http.StatusOK, map[string]any{"access_token": token, "expires_in": st.tokenSeconds, "token_type": "Bearer"})
}
