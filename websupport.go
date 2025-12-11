package websupport

import (
    "fmt"

    "github.com/caddyserver/caddy/v2"
    "github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
    libweb "github.com/libdns/websupport/websupport"
)

// Provider is a thin Caddy wrapper around the libdns/websupport Provider.
type Provider struct{ *libweb.Provider }

func init() {
    caddy.RegisterModule(Provider{})
}

// CaddyModule returns module info for Caddy.
func (Provider) CaddyModule() caddy.ModuleInfo {
    return caddy.ModuleInfo{
        ID:  "dns.providers.websupport",
        New: func() caddy.Module { return &Provider{new(libweb.Provider)} },
    }
}

// Provision resolves placeholders and validates required fields.
func (p *Provider) Provision(ctx caddy.Context) error {
    p.Provider.APIKey = caddy.NewReplacer().ReplaceAll(p.Provider.APIKey, "")
    p.Provider.APISecret = caddy.NewReplacer().ReplaceAll(p.Provider.APISecret, "")
    p.Provider.ServiceID = caddy.NewReplacer().ReplaceAll(p.Provider.ServiceID, "")
    if p.Provider.APIKey == "" || p.Provider.APISecret == "" || p.Provider.ServiceID == "" {
        return fmt.Errorf("missing required configuration: api_key, api_secret and service_id are required")
    }
    // APIBase is optional; leave default in libdns provider if empty
    return nil
}

// UnmarshalCaddyfile sets up the provider from a Caddyfile block or single-arg form.
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
    d.Next() // consume directive name

    // Block form
    if d.NextArg() {
        // support a single-arg shorthand if people pass JSON-like or a single token (not ideal)
        // here we'll treat a single arg as API key only which is probably not useful; prefer block
        p.Provider.APIKey = d.Val()
        if d.NextArg() {
            p.Provider.APISecret = d.Val()
        }
    } else {
        for nesting := d.Nesting(); d.NextBlock(nesting); {
            switch d.Val() {
            case "api_key":
                if d.NextArg() {
                    p.Provider.APIKey = d.Val()
                } else {
                    return d.ArgErr()
                }
            case "api_secret":
                if d.NextArg() {
                    p.Provider.APISecret = d.Val()
                } else {
                    return d.ArgErr()
                }
            case "service_id":
                if d.NextArg() {
                    p.Provider.ServiceID = d.Val()
                } else {
                    return d.ArgErr()
                }
            case "api_base":
                if d.NextArg() {
                    p.Provider.APIBase = d.Val()
                } else {
                    return d.ArgErr()
                }
            default:
                return d.Errf("unrecognized subdirective '%s'", d.Val())
            }
        }
    }

    if d.NextArg() {
        return d.Errf("unexpected argument '%s'", d.Val())
    }

    // basic validation: require all three
    if p.Provider.APIKey == "" || p.Provider.APISecret == "" || p.Provider.ServiceID == "" {
        return d.Err("missing required API credentials: api_key, api_secret, service_id")
    }

    return nil
}

// Interface guards
var (
    _ caddyfile.Unmarshaler = (*Provider)(nil)
    _ caddy.Provisioner     = (*Provider)(nil)
)
