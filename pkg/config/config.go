package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

func NewConfig(path string, name string, format string) (*Config, error) {
	v := viper.New()
	var config *Config
	var err error

	v.SetConfigName(name)
	v.SetConfigType(format)

	if path != "" {
		v.AddConfigPath(path)
	}

	v.AddConfigPath(".")
	v.AutomaticEnv()   // read in environment variables that match, if they exist replace config from file
	v.SetEnvPrefix("") // if it has a prefix, it will be replaced by _
	replacer := strings.NewReplacer(".", "_")

	v.SetEnvKeyReplacer(replacer)

	for _, e := range os.Environ() {
		split := strings.Split(e, "=")
		k := split[0]

		if strings.HasPrefix(k, "") { // find variable with prefix on SetEnvPrefix
			key := strings.ToLower(strings.Join(strings.Split(k, "_")[0:], "."))
			errBind := v.BindEnv(key) // bind env to config
			if errBind != nil {
				fmt.Println("error when bind env: ", errBind.Error())
			}
		}
	}

	if err = v.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			fmt.Println(err.Error())
			return config, fmt.Errorf("gagal membaca file konfigurasi: %w", err)
		}
	}

	v.AllSettings()
	err = v.Unmarshal(&config)
	if err != nil {
		return config, err
	}

	return config, nil
}

type Config struct {
	App        App        `mapstructure:"app"`
	HttpServer HttpServer `mapstructure:"http_server"`
	HttpClient HttpClient `mapstructure:"http_client"`
	GrpcServer GrpcServer `mapstructure:"grpc_server"`
	GrpcClient GrpcClient `mapstructure:"grpc_client"`
	Logs       Logs       `mapstructure:"logs"`
	MySql      MySql      `mapstructure:"mysql"`
	Redis      Redis      `mapstructure:"redis"`
	RMQ        RMQ        `mapstructure:"rabbitmq"`
}

type (
	App struct {
		Name        string `mapstructure:"name"`
		Environment string `mapstructure:"environment"`
		BaseDir     string `mapstructure:"base_dir"`
	}

	HttpServer struct {
		Port         string        `mapstructure:"port"`
		Timeout      time.Duration `mapstructure:"timeout"`
		ReadTimeout  time.Duration `mapstructure:"read_timeout"`
		WriteTimeout time.Duration `mapstructure:"write_timeout"`
		UseHttp2     bool          `mapstructure:"use_http2"`
		UseSSL       bool          `mapstructure:"use_ssl"`
		SSLCert      string        `mapstructure:"ssl_cert"`
		SSLKey       string        `mapstructure:"ssl_key"`
		SSLCa        string        `mapstructure:"ssl_ca"`
	}

	HttpClient struct {
		InsecureSkipVerify bool          `mapstructure:"insecure_skip_verify"`
		UseSSL             bool          `mapstructure:"use_ssl"`
		Timeout            time.Duration `mapstructure:"timeout"`
		RetryCount         int           `mapstructure:"retry_count"`
		RetryWaitTime      time.Duration `mapstructure:"retry_wait_time"`
	}

	GrpcServer struct {
		Address        string        `mapstructure:"address"`
		Timeout        time.Duration `mapstructure:"timeout"`
		UseSSL         bool          `mapstructure:"use_ssl"`
		SSLCert        string        `mapstructure:"ssl_cert"`
		SSLKey         string        `mapstructure:"ssl_key"`
		SSLCa          string        `mapstructure:"ssl_ca"`
		WithReflection bool          `mapstructure:"with_reflection"`
	}

	GrpcClient struct {
		UseSSL       bool   `mapstructure:"use_ssl"`
		SSLCert      string `mapstructure:"ssl_cert"`
		SSLKey       string `mapstructure:"ssl_key"`
		SSLCa        string `mapstructure:"ssl_ca"`
		OtherService string `mapstructure:"other_service"`
	}

	MySql struct {
		DriverName  string        `mapstructure:"driver_name"`
		Url         string        `mapstructure:"url"`
		MaxIdleCon  int           `mapstructure:"max_idle_con"`
		MaxOpenCon  int           `mapstructure:"max_open_con"`
		MaxLifeTime time.Duration `mapstructure:"max_life_time"`
	}

	Redis struct {
		Address  string `mapstructure:"address"`
		Password string `mapstructure:"password"`
		Db       int    `mapstructure:"db"`
	}

	Logs struct {
		Level  string `mapstructure:"level"`
		Path   string `mapstructure:"path"`
		Name   string `mapstructure:"name"`
		Format string `mapstructure:"format"`
	}

	RMQ struct {
		ServerExchange string `mapstructure:"server_exchange"`
		ClientExchange string `mapstructure:"client_exchange"`
		Url            string `mapstructure:"url"`
		UrlSSL         string `mapstructure:"url_ssl"`
		UseSSL         bool   `mapstructure:"use_ssl"`
		CertPath       string `mapstructure:"cert_path"`
		ClientCertPath string `mapstructure:"client_cert_path"`
		ClientKeyPath  string `mapstructure:"client_key_path"`
		XDelay         int    `mapstructure:"x_delay"`
		QueueName      string `mapstructure:"queue_name"`
	}
)
