// Package steam_js contains buddy's own JS payloads, executed inside of the Steam client
// using SteamInputExtended's CEF injector.
package steam_js

import (
	"context"
	"embed"
	"text/template"

	"github.com/Alia5/SteamInputExtended/steamcef/cefinject"

	appconfig "github.com/Alia5/steaminputdb.com/buddy-app/config"
	"github.com/Alia5/steaminputdb.com/buddy-app/steam"
)

const (
	leftDelim   = "<<%"
	rightDelim  = "%>>"
	distDir     = "templates/dist/"
	templateExt = ".js.tmpl"
)

//go:embed templates/dist/*.js.tmpl
var templates embed.FS

type payload struct {
	name string
	tmpl *template.Template
}

func mustParse(name string) payload {
	source, err := templates.ReadFile(distDir + name + templateExt)
	if err != nil {
		panic(err)
	}
	return payload{
		name: name,
		tmpl: template.Must(template.New(name).Delims(leftDelim, rightDelim).Parse(string(source))),
	}
}

func execute[R any](ctx context.Context, cfg *appconfig.Steam, p payload, args any) (R, error) {
	return executeInTab[R](ctx, cfg, p, cefinject.DefaultTab, args)
}

func executeInTab[R any](ctx context.Context, cfg *appconfig.Steam, p payload, tab string, args any) (R, error) {
	return cefinject.NewExecutor(steam.CEFConfig(cfg)).ExecuteInTab[R](ctx, p.name, tab, p.tmpl, args)
}
