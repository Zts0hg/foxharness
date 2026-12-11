package agenthost

import (
	"context"

	"github.com/Zts0hg/foxharness/agent"
)

/* New returns only the public host contract and never a typed nil interface. */
func New(ctx context.Context, config agent.Config) (agent.Host, error) {
	host, err := newHost(ctx, config)
	if err != nil {
		return nil, err
	}
	return host, nil
}
