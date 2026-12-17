package vulpine

import (
	"context"

	"github.com/Zts0hg/vulpine/agent"
	"github.com/Zts0hg/vulpine/internal/agenthost"
)

/*
New validates explicit configuration and creates a headless, reusable host over
Vulpine's existing runtime. The host owns its startup catalog and sessions until
Close succeeds. A construction failure returns a nil host and a typed failure.
*/
func New(ctx context.Context, config agent.Config) (agent.Host, error) {
	return agenthost.New(ctx, config)
}
