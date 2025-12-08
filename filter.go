package basic_auth_user

import (
	"net/http"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/caddyserver/caddy/v2/caddyconfig/httpcaddyfile"
	"github.com/caddyserver/caddy/v2/modules/caddyhttp"
	"go.uber.org/zap"
)

func init() {
	caddy.RegisterModule(BasicAuthUser{})
	httpcaddyfile.RegisterHandlerDirective("basic_auth_user", parseCaddyfile)
}

type BasicAuthUser struct{}

func (BasicAuthUser) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.basic_auth_user",
		New: func() caddy.Module { return new(BasicAuthUser) },
	}
}

func (m *BasicAuthUser) ServeHTTP(w http.ResponseWriter, r *http.Request, next caddyhttp.Handler) error {
	if userID, _, ok := r.BasicAuth(); ok {
		extra := r.Context().Value(caddyhttp.ExtraLogFieldsCtxKey).(*caddyhttp.ExtraLogFields)
		if extra != nil {
			extra.Add(zap.String("remote_user", userID))
		}
	}
	return next.ServeHTTP(w, r)
}

func parseCaddyfile(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	return new(BasicAuthUser), nil
}

func (*BasicAuthUser) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	return nil
}

var (
	_ caddyhttp.MiddlewareHandler = (*BasicAuthUser)(nil)
	_ caddyfile.Unmarshaler       = (*BasicAuthUser)(nil)
)