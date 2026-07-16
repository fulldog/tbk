package platform

import (
	"sort"

	"tbk/internal/config"

	"go.uber.org/zap"
)

func NewAdapters(cfg map[string]config.PlatformConfig, log *zap.Logger) []Adapter {
	names := make([]string, 0, len(cfg))
	for name := range cfg {
		names = append(names, name)
	}
	sort.Strings(names)

	adapters := make([]Adapter, 0, len(names))
	for _, name := range names {
		platformCfg := cfg[name]
		if !platformCfg.Enabled {
			continue
		}
		if platformCfg.Mock {
			adapters = append(adapters, NewMockAdapter(name))
			continue
		}
		adapters = append(adapters, NewHTTPAdapter(name, platformCfg, log))
	}
	return adapters
}
