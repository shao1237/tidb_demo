package conf

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/viper"
)

// Config 定義了整個應用程式的設定結構
type Config struct {
	// Server 包含 HTTP 伺服器的相關設定
	Server struct {
		Addr string `mapstructure:"addr"` // 伺服器監聽位址 (例如 ":8080")
	} `mapstructure:"server"`
	
	// Database 包含資料庫連線的相關設定
	Database struct {
		// TiDB 包含 TiDB 資料庫的連線設定
		TiDB struct {
			DSN string `mapstructure:"dsn"` // 資料來源名稱 (Data Source Name)
		} `mapstructure:"tidb"`
	} `mapstructure:"database"`
}

// Load 負責載入並解析 YAML 設定檔，若無設定檔則使用預設值
func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigFile("config.yaml") // 指定設定檔名稱為 config.yaml
	v.SetConfigType("yaml")       // 設定檔案格式為 YAML

	// 設定預設的伺服器監聽位址與資料庫連線字串
	v.SetDefault("server.addr", ":8080")
	v.SetDefault("database.tidb.dsn", "root:@tcp(127.0.0.1:4000)/test?parseTime=true&charset=utf8mb4")

	// 嘗試讀取設定檔
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		// 若僅是設定檔不存在，則印出警告並繼續使用預設配置
		if errors.As(err, &notFound) {
			fmt.Fprintln(os.Stderr, "警告: 找不到 config.yaml 設定檔，將使用預設設定項目")
		} else {
			return nil, fmt.Errorf("讀取 config.yaml 失敗: %w", err)
		}
	}

	var cfg Config
	// 將解析後的設定值解構對應至 Config 結構體
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("解析設定結構失敗: %w", err)
	}

	return &cfg, nil
}
