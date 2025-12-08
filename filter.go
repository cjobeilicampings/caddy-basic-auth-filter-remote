package basic_auth_user

import (
	"net/http"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
)

func init() {
	caddy.RegisterModule(BasicAuthUser{})
	httpcaddyfile.RegisterHandlerDirective("basic_auth_user", parseCaddyfile)
}

// BasicAuthUser extracts username from Basic Auth and exposes it as a variable.
type BasicAuthUser struct{}

func (BasicAuthUser) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.basic_auth_user",
		New: func() caddy.Module { return new(BasicAuthUser) },
	}
}

func (m *BasicAuthUser) ServeHTTP(w http.ResponseWriter, r *http.Request, next caddyhttp.Handler) error {
	if userID, _, ok := r.BasicAuth(); ok {
		caddyhttp.SetVar(r.Context(), "remote_user", userID)
	}
	return next.ServeHTTP(w, r)
}

func parseCaddyfile(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	var m BasicAuthUser
	return &m, nil
}

var (
	_ caddyhttp.MiddlewareHandler = (*BasicAuthUser)(nil)
	_ caddyfile.Unmarshaler       = (*BasicAuthUser)(nil)
)

func (*BasicAuthUser) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	return nil
}