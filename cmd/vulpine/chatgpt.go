package main

import (
	"github.com/Zts0hg/vulpine/internal/chatgpt"
	"github.com/Zts0hg/vulpine/internal/tui"
)

/* planControls supplies status information. Login and model actions use the live connection service. */
func planControls(id string) tui.PlanControls {
	return tui.PlanControls{Account: id, Usage: chatgpt.UsageURL}
}
