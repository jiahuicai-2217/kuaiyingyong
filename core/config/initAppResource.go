package config

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"codeup.aliyun.com/5f197749db0493ecef90a948/Maplehaze-ADX/adx_common/nacos"
	"gopkg.in/yaml.v3"
)

// 读写锁
var lock sync.RWMutex

var appConfig = &Config{}

// 获得要监听的 nacos 配置  这部分进行按需加载 ，跟mse 的的配置信息保持一致就行
func getNacosConfig() []nacos.NacosConfig {
	return []nacos.NacosConfig{
		nacos.NewNacosConfig(nacos.ConfigNamespaceTech, "prod", "tech.hologres.yaml"),
		nacos.NewNacosConfig(nacos.ConfigNamespaceTech, "prod", "tech.mysql.yaml"),
		nacos.NewNacosConfig(nacos.ConfigNamespaceTech, "prod", "tech.redis.yaml"),
	}
}

func init() {
	nacosConfig := getNacosConfig()
	config := nacos.NewMultiNacosConfig(nacosConfig)

	// 添加配置变更监听器
	listener := nacos.ConfigListenerFunc(func(event nacos.ConfigChangeEvent) error {
		fmt.Println("nacos config change event", event)
		if err := SetOrUpdateConfig(event.Content, event.DataID); err != nil {
			fmt.Printf("nacos set or update config by cache key %s failed: %v \n", event.DataID, err)
			return err
		}
		fmt.Println("nacos set or update config by cache key success", event.DataID)
		lock.Lock()
		defer lock.Unlock()
		SetConfig(appConfig)
		return nil
	})
	if err := nacos.InitWithConfig(config); err != nil {
		log.Fatalf("初始化失败: %v", err)
	}

	if err := nacos.AddGlobalListener(listener); err != nil {
		log.Fatalf("添加全局配置监听器失败: %v", err)
	}

	for _, cacheKey := range config.Configs {
		content, err := nacos.GetConfigByCacheKey(cacheKey.NacosConfig.CacheKey)
		if err != nil {
			panic(fmt.Sprintf("nacos get config by cache key %s failed: %v", cacheKey.NacosConfig.CacheKey, err))
		}
		if err := SetOrUpdateConfig(content, cacheKey.NacosConfig.DataID); err != nil {
			panic(fmt.Sprintf("nacos set or update config by cache key %s failed: %v", cacheKey.NacosConfig.CacheKey, err))
		}
	}
	jsonData, err := json.Marshal(appConfig)
	if err != nil {
		panic(fmt.Sprintf("json marshal appConfig failed: %v", err))
	}
	fmt.Println("appConfig", string(jsonData))
	SetConfig(appConfig)

}

// SetOrUpdateConfig 设置或更新配置
func SetOrUpdateConfig(content string, dataID string) error {
	lock.Lock()
	defer lock.Unlock()
	switch dataID {
	case "tech.hologres.yaml", "tech.mysql.yaml", "tech.redis.yaml":
		// 解析holo配置
		if err := yaml.Unmarshal([]byte(content), &appConfig); err != nil {
			return err
		}
		appConfig.Hologres.Connection.Dbname = "app_chigua_playlet"
	default:
		if err := yaml.Unmarshal([]byte(content), &appConfig); err != nil {
			return err
		}
	}
	return nil
}

func CloseNacosApp() {
	nacos.Close()
}
