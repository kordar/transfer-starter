package transfer_starter

import (
	"fmt"
	"log/slog"

	"github.com/gin-gonic/gin"
	ginsysstarterfx "github.com/kordar/ginsys-starter/fx/v2"
	gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
	redissession "github.com/kordar/gotransfer-redis"
	"github.com/kordar/gotransfer/resolver"
	"github.com/kordar/gotransfer/service"
	"github.com/redis/go-redis/v9"
	"github.com/spf13/cast"
	"go.uber.org/fx"
)

// ModuleConfig 传输模块配置
type ModuleConfig struct {
	Enabled            bool
	RoutePrefix        string
	RedisKeyPrefix     string
	AutoRegisterRoutes bool
}

type cfgModule struct {
	name  string
	index int
}

var _ gocfgmodulefx.GoCfgModule = cfgModule{}
var _ gocfgmodulefx.GoCfgIndex = cfgModule{}

type Option func(*cfgModule)

// WithIndex 设置加载优先级
func WithIndex(index int) Option {
	return func(s *cfgModule) {
		s.index = index
	}
}

// StarterModule 返回可注册到 gocfg-load-module/fx 的传输模块适配器
func StarterModule(name string, opts ...Option) gocfgmodulefx.GoCfgModule {
	c := &cfgModule{name: name}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (m cfgModule) Name() string { return m.name }

func (m cfgModule) Index() int { return m.index }

func (m cfgModule) Load(data any) []fx.Option {
	slog.Info("Module Load Complete", "module", "transfer-starter(fx)")
	return []fx.Option{Module(buildModuleConfig(data))}
}

// Module 返回传输模块 fx.Option。
// 需要上层提供 resolver.StorageResolver（可通过 group:"transfer-storage-resolvers" 聚合）。
func Module(config ModuleConfig) fx.Option {
	if !config.Enabled {
		return fx.Options()
	}
	if config.RoutePrefix == "" {
		config.RoutePrefix = DefaultRoutePrefix
	}

	return fx.Module("transfer-starter",
		fx.Supply(config),
		fx.Provide(
			provideChunkTransferService,
			provideTransferController,
		),
		fx.Options(routeOptions(config)...),
	)
}

func routeOptions(config ModuleConfig) []fx.Option {
	if !config.AutoRegisterRoutes {
		return nil
	}
	return []fx.Option{
		fx.Provide(
			fx.Annotate(
				provideTransferRouter(config.RoutePrefix),
				fx.ResultTags(fmt.Sprintf(`group:"%s"`, ginsysstarterfx.RouterIocGroup.Value())),
			),
		),
	}
}

// StorageResolverParams 由应用层注入的存储解析器集合
type StorageResolverParams struct {
	fx.In
	Resolvers []resolver.StorageResolver `group:"transfer-storage-resolvers"`
}

type transferServiceParams struct {
	fx.In
	Config    ModuleConfig
	Resolvers StorageResolverParams
	Redis     redis.UniversalClient `optional:"true"`
}

func provideChunkTransferService(p transferServiceParams) service.ChunkTransferService {
	chain := resolver.NewChain(p.Resolvers.Resolvers...)
	storeOpts := make([]redissession.RedisStoreOption, 0, 1)
	if p.Config.RedisKeyPrefix != "" {
		storeOpts = append(storeOpts, redissession.WithRedisKeyPrefix(p.Config.RedisKeyPrefix))
	}
	return service.NewChunkTransferService(service.Config{
		Resolver:     chain,
		SessionStore: redissession.NewStore(p.Redis, storeOpts...),
	})
}

func provideTransferController(svc service.ChunkTransferService) *TransferController {
	return NewTransferController(svc)
}

func provideTransferRouter(prefix string) func(*TransferController) func(*gin.Engine) {
	return func(ctrl *TransferController) func(*gin.Engine) {
		return func(router *gin.Engine) {
			RegisterRoutes(router.Group("/"), ctrl, prefix)
		}
	}
}

func buildModuleConfig(data any) ModuleConfig {
	cfg := ModuleConfig{
		Enabled:            true,
		RoutePrefix:        DefaultRoutePrefix,
		AutoRegisterRoutes: true,
	}
	section := cast.ToStringMap(data)
	if len(section) == 0 {
		return cfg
	}
	if section["enabled"] != nil {
		cfg.Enabled = cast.ToBool(section["enabled"])
	}
	if v := cast.ToString(section["route_prefix"]); v != "" {
		cfg.RoutePrefix = v
	}
	if v := cast.ToString(section["redis_key_prefix"]); v != "" {
		cfg.RedisKeyPrefix = v
	}
	if section["auto_register_routes"] != nil {
		cfg.AutoRegisterRoutes = cast.ToBool(section["auto_register_routes"])
	}
	return cfg
}
