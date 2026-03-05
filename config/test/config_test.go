package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"

	config2 "github.com/mengnan827/xy/config"
	"github.com/mengnan827/xy/config/env"
	"github.com/mengnan827/xy/config/nacos"
	"github.com/nacos-group/nacos-sdk-go/clients"
	"github.com/nacos-group/nacos-sdk-go/common/constant"
	"github.com/nacos-group/nacos-sdk-go/vo"
)

func TestConfig(t *testing.T) {
	// 对应 appName
	if err := os.Setenv("app_data_id", "contract_test.yaml"); err != nil {
		t.Fatal(err)
	}
	// 对应 group
	if err := os.Setenv("app_group", "contract"); err != nil {
		t.Fatal(err)
	}
	// 对应 env
	if err := os.Setenv("app_namespace", "test"); err != nil {
		t.Fatal(err)
	}
	// 对应 nacos url
	if err := os.Setenv("app_config_url", "mse-af285070-nacos-ans.mse.aliyuncs.com"); err != nil {
		t.Fatal(err)
	}
	envConfig := config2.New(config2.WithSource(env.NewSource()))
	if err := envConfig.Load(); err != nil {
		t.Fatal(err)
	}

	type Env struct {
		AppDataId     string `json:"app_data_id"`
		AppGroup      string `json:"app_group"`
		AppNamespace  string `json:"app_namespace"`
		AppConfigUrl  string `json:"app_config_url"`
		AppConfigPort string `json:"app_config_port"`
	}
	env := new(Env)
	if err := envConfig.Scan(&env); err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%v", env)

	// nacos
	clientConfig := &constant.ClientConfig{
		TimeoutMs:           3000,
		NamespaceId:         env.AppNamespace,
		NotLoadCacheAtStart: true,
		LogDir:              "/tmp/nacos/log",
		CacheDir:            "/tmp/nacos/cache",
		LogLevel:            "debug",
	}
	port, err := envConfig.Value("app_config_port").Int()
	if errors.Is(err, config2.ErrKeyNotFound) {
		port = 8848
	}
	serverConfig := []constant.ServerConfig{
		*constant.NewServerConfig(env.AppConfigUrl, uint64(port)),
	}
	nacosClient, err := clients.NewConfigClient(vo.NacosClientParam{
		ClientConfig:  clientConfig,
		ServerConfigs: serverConfig,
	})
	if err != nil {
		t.Fatal(err)
	}
	nacosConfig := config2.New(config2.WithSource(
		nacos.NewConfigSource(nacosClient,
			nacos.WithDataID(env.AppDataId),
			nacos.WithGroup(env.AppGroup))))
	if err = nacosConfig.Load(); err != nil {
		t.Fatal(err)
	}
	type AppInfo struct {
		App struct {
			Env  string `json:"env"`
			Name string `json:"name"`
		} `json:"app"`
	}
	appInfo := new(AppInfo)
	if err = nacosConfig.Scan(appInfo); err != nil {
		t.Fatal(err)
	}
	bt, err := json.Marshal(appInfo)
	fmt.Println(string(bt), err)

}
