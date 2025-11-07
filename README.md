# cleannacos - 纯 Nacos 配置读取库

`cleannacos` 只从 Nacos 读取配置：DSN 描述 Nacos 服务端，配置结构体的 `nacos-*` tag 描述每个字段来自哪个 dataId、哪个 group、哪个 namespace。

```go
type Config struct {
	Server struct {
		Addr string `yaml:"addr" nacos-required:"true" nacos-description:"监听地址"`
	} `nacos-data-id:"server.yaml"`

	Database struct {
		Hosts []string `yaml:"hosts" nacos-separator:"|" nacos-default:"db-a|db-b"`
	} `nacos-data-id:"db.yaml" nacos-group:"DATABASE"`
}

var cfg Config
err := cleannacos.ReadConfig(ctx, "nacos://127.0.0.1:8848?group=DEFAULT_GROUP", &cfg)
```

## 特性

- **纯 Nacos 数据源**：没有环境变量层、没有本地文件层，取值链路只有「Nacos 内容 → 默认值 → 必填校验」。
- **按字段声明数据源**：`nacos-data-id` 可以出现在任意层级，按模块把配置拆到多个 dataId。
- **默认值与必填**：字段仍是零值时套 `nacos-default`，之后 `nacos-required` 字段必须持有值。
- **描述输出**：`GetDescription` 按 `dataId:键路径` 列出所有会读取的配置项、说明、默认值与必填标记。
- **变更监听**：`Watch[T]` 同时监听结构体声明的全部 dataId，回调串行化，配合 `atomic.Pointer[T]` 即可无数据竞争地热更新。
- **多格式**：`.yaml` / `.yml` / `.json` / `.toml`，由 dataId 后缀决定解析器。

## 安装

```bash
go get github.com/soyacen/cleannacos
```

## 快速开始

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/soyacen/cleannacos"
)

type ServerOptions struct {
	Addr    string `yaml:"addr" nacos-required:"true" nacos-description:"监听地址"`
	Debug   bool   `yaml:"debug" nacos-default:"false" nacos-description:"开启调试日志"`
	Timeout string `yaml:"timeout" nacos-default:"5s" nacos-description:"请求超时"`
}

type DatabaseOptions struct {
	Host string `yaml:"host" nacos-required:"true" nacos-description:"数据库地址"`
	Port int    `yaml:"port" nacos-default:"5432" nacos-description:"数据库端口"`
}

type Config struct {
	Server   ServerOptions   `nacos-data-id:"server.yaml"`
	Database DatabaseOptions `nacos-data-id:"db.yaml" nacos-group:"DATABASE"`
}

func main() {
	var cfg Config

	// Nacos 内容 → nacos-default → nacos-required
	if err := cleannacos.ReadConfig(context.Background(), "nacos://127.0.0.1:8848?group=DEFAULT_GROUP", &cfg); err != nil {
		log.Fatal(err)
	}

	description, err := cleannacos.GetDescription(&cfg, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(description)
}
```

可运行示例见 [example/simple](example/simple)（每个标签都用了一遍）与 [example/watch](example/watch)。
