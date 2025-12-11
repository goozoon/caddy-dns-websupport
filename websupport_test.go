package websupport

import (
    "testing"

    "github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
    libweb "github.com/libdns/websupport/websupport"
)

func TestEmptyConfigFails(t *testing.T) {
    config := "websupport"
    dispenser := caddyfile.NewTestDispenser(config)
    p := Provider{&libweb.Provider{}}

    err := p.UnmarshalCaddyfile(dispenser)
    if err == nil {
        t.Fatal("expected UnmarshalCaddyfile to fail for empty config")
    }
}

func TestBlockConfigParses(t *testing.T) {
    config := `websupport {
        api_key test-key
        api_secret test-secret
        service_id 12345
    }`
    dispenser := caddyfile.NewTestDispenser(config)
    p := Provider{&libweb.Provider{}}

    err := p.UnmarshalCaddyfile(dispenser)
    if err != nil {
        t.Fatalf("unexpected error parsing config: %v", err)
    }
}
