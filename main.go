package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/signal"
	"syscall"

	"github.com/chihqiang/ten-go/core/conf"
	"github.com/chihqiang/ten-go/core/logger"
	"github.com/chihqiang/ten-go/core/service"
	"github.com/chihqiang/ten-go/rest"

	"chihqiang/ten-admin/config"
	"chihqiang/ten-admin/route"
	"chihqiang/ten-admin/svc"
	"chihqiang/ten-admin/task"
)

func main() {
	// 1. 加载配置：默认值来自结构体 tag，允许环境变量覆盖。
	var cfg config.Config
	if err := conf.Load("config.yaml", &cfg, conf.UseEnv()); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			logger.Fatal("加载配置失败", logger.Err(err))
		}
		if err := conf.FillDefault(&cfg); err != nil {
			logger.Fatal("填充配置默认值失败", logger.Err(err))
		}
	}
	if err := cfg.Validate(); err != nil {
		logger.Fatal("配置校验失败", logger.Err(err))
	}
	if cfg.JWT.AllowInsecureSecret {
		logger.Warn("jwt.allowInsecureSecret=true：正在使用开发密钥，生产环境必须更换 JWT 密钥并关闭该开关")
	}

	// 2. HTTP 服务：认证与权限由 route 按分组挂载，这里不设全局认证。
	server, err := rest.NewServer(cfg.Config, cfg.ServerOptions()...)
	if err != nil {
		logger.Fatal("创建 HTTP 服务失败", logger.Err(err))
	}

	// 3. 初始化核心组件；业务 Logic/Handler 由 route.Register 装配。
	ctx := context.Background()
	core, err := svc.NewServiceContext(ctx, cfg)
	if err != nil {
		logger.Fatal("初始化核心组件失败", logger.Err(err))
	}
	if err := route.Register(server, core); err != nil {
		core.Close()
		logger.Fatal("初始化应用失败", logger.Err(err))
	}

	defer core.Close()

	// 4. 生命周期：HTTP 服务 + 日志同步 + 信号处理。
	sg := service.NewServiceGroup()
	sg.Add(task.NewTask(ctx, core))
	server.Register(sg)

	// sg.Start 在所有服务退出后返回；关闭流程必须先等 sg.Stop 完成，
	// 否则 defer core.Close 会在运行中的任务仍访问 DB/Redis 时提前关闭资源。
	done := make(chan struct{})
	go func() {
		sg.Start()
		close(done)
	}()

	// 打印注册的路由，便于排查 404。
	_ = server.PrintRoutes(os.Stdout)

	logger.Info("服务启动",
		logger.String("addr", server.Addr()),
		logger.String("driver", string(cfg.DB.Driver)))

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	select {
	case <-sig:
		logger.Info("收到退出信号，开始优雅关闭")
		sg.Stop()
		<-done
	case <-done:
		// 服务自行退出（例如端口占用导致启动失败），仍需停止调度器等组件。
		logger.Warn("服务已退出")
		sg.Stop()
	}
}
