package config

// RouterConfig 路由引擎配置（Phase 2 增强）
type RouterConfigV2 struct {
	DefaultStrategy string            `mapstructure:"default_strategy"`
	Timeout         TimeoutConfig     `mapstructure:"timeout"`
	HealthCheck     HealthCheckCfg    `mapstructure:"health_check"`
	ModelAliases    map[string]Alias  `mapstructure:"model_aliases"`
	EquivGroups     map[string][]string `mapstructure:"equivalence_groups"`
	FallbackChains  map[string][]string `mapstructure:"fallback_chains"`
	StrategyWeights StrategyWeights   `mapstructure:"strategy_weights"`
	MaxFallbacks    int               `mapstructure:"max_fallbacks"`
}

type HealthCheckCfg struct {
	Enabled        bool   `mapstructure:"enabled"`
	IntervalSec    int    `mapstructure:"interval_sec"`
	DegradeOnFail  int    `mapstructure:"degrade_on_fail"`
	RecoverOnOK    int    `mapstructure:"recover_on_ok"`
	BaseCooldownSec int   `mapstructure:"base_cooldown_sec"`
	SuccessRateMin float64 `mapstructure:"success_rate_min"`
}

type Alias struct {
	Candidates []string `mapstructure:"candidates"`
	Strategy   string   `mapstructure:"strategy"`
}

type StrategyWeights struct {
	Quality float64 `mapstructure:"quality"`
	Cost    float64 `mapstructure:"cost"`
	Latency float64 `mapstructure:"latency"`
	Avail   float64 `mapstructure:"avail"`
}

func DefaultStrategyWeights() StrategyWeights {
	return StrategyWeights{
		Quality: 0.4,
		Cost:    0.3,
		Latency: 0.2,
		Avail:   0.1,
	}
}
