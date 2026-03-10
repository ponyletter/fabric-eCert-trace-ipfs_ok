package settings

import (
	"github.com/spf13/viper"
)

var Conf = new(Config)

type Config struct {
	App   *App   `mapstructure:"app"`
	Jwt   *Jwt   `mapstructure:"jwt"`
	Mysql *Mysql `mapstructure:"mysql"`
	Ipfs  *Ipfs  `mapstructure:"ipfs"`
}
type App struct {
	Name string `mapstructure:"name"`
	Mode string `mapstructure:"mode"`
	Port int    `mapstructure:"port"`
	Salt string `mapstructure:"salt"`
}
type Jwt struct {
	Secret string `mapstructure:"secret"`
	Issuer string `mapstructure:"issuer"`
}
type Mysql struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Charset  string `mapstructure:"charset"`
	Db       string `mapstructure:"db"`
}
type Ipfs struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

func Init() (err error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./settings")
	err = viper.ReadInConfig()
	if err != nil {
		return err
	}
	err = viper.Unmarshal(Conf)
	if err != nil {
		return err
	}
	return nil
}
