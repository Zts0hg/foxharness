package main

import (
	"github.com/Zts0hg/vulpine/internal/mcpintegration"
	"github.com/Zts0hg/vulpine/internal/packageloader"
	vulpineruntime "github.com/Zts0hg/vulpine/internal/runtime"
	"github.com/Zts0hg/vulpine/internal/tools"
)

/* mountExternalTools composes capabilities before permissions and frozen selection. */
func mountExternalTools(registry tools.Registry, services vulpineruntime.SessionServices) error {
	if err := mcpintegration.Mount(registry, services); err != nil {
		return err
	}
	return packageloader.Mount(registry, services)
}
