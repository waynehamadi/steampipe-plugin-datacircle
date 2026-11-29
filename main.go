package main

import (
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/waynehamadi/steampipe-plugin-datacircle/datacircle"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{PluginFunc: datacircle.Plugin})
}
