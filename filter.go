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
	httpcaddyfile.RegisterDirectiveOrder("basic_auth_user", httpcaddyfile.Before, "basicauth")
}

type BasicAuthUser struct{}

func (BasicAuthUser) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "http.handlers.basic_auth_user",
		New: func() caddy.Module { return new(BasicAuthUser) },
	}
}

func (m *BasicAuthUser) ServeHTTP(w http.ResponseWriter, r *http.Request, next caddyhttp.Handler) error {
	userID, _, _ := r.BasicAuth()
	if userID != "" {
		w.Header().Set("X-Remote-User", userID)
	}

	if elf, ok := r.Context().Value(caddyhttp.ExtraLogFieldsCtxKey).(*caddyhttp.ExtraLogFields); ok {
		elf.Add(zap.String("remote_user", userID))
	}
	return next.ServeHTTP(w, r)
}

func parseCaddyfile(h httpcaddyfile.Helper) (caddyhttp.MiddlewareHandler, error) {
	return new(BasicAuthUser), nil
}

func (*BasicAuthUser) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	d.Next() // consume directive name
	return nil
}

var (
	_ caddyhttp.MiddlewareHandler = (*BasicAuthUser)(nil)
	_ caddyfile.Unmarshaler       = (*BasicAuthUser)(nil)
)