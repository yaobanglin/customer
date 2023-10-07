package conf

import (
	"fmt"
	"os"
	"runtime"

	"gopkg.in/yaml.v3"
)

type chatFilter struct {
	Prefixs  []string `yaml:"prefixs,omitempty"`
	Suffix   []string `yaml:"suffixs,omitempty"`
	Contains []string `yaml:"contains,omitempty"`
}
type conf struct {
	Path string `yaml:"path,omitempty"`
	Type int32  `yaml:"type,omitempty"`
	Pid  int32  `yaml:"-"`
	WS   struct {
		Host    string `yaml:"host,omitempty"`
		Path    string `yaml:"path,omitempty"`
		Timeout int    `yaml:"timeout,omitempty"`
	} `yaml:"ws"`
	ChatFilter map[int]chatFilter `yaml:"chat_filter,omitempty"`
	Log        struct {
		Level int16 `yaml:"level,omitempty"`
		Mode  int16 `yaml:"mode,omitempty"`
	} `yaml:"log,omitempty"`
}

var g_conf = &conf{
	Pid: int32(os.Getegid()),
}

func init() {
	g_conf.WS.Host = "ws://robot.capcard.net"
	g_conf.WS.Path = "/api/wxrobot/client"
	g_conf.WS.Timeout = 5
	g_conf.Type = 1
	g_conf.Path, _ = os.Getwd()
	if runtime.GOOS == "windows" {
		if len(g_conf.Path) == 0 ||
			g_conf.Path[0] == 'C' ||
			g_conf.Path[0] == 'c' {
			g_conf.Path = "C:\\Users\\Public\\Wechat"
		}
	} else if len(g_conf.Path) == 0 {
		g_conf.Path = "~/Wechat"
	}
	g_conf.Path = fmt.Sprintf("%s%c", g_conf.Path, os.PathSeparator)
	bytes, err := os.ReadFile("libclient.yaml")
	if err == nil {
		yaml.Unmarshal(bytes, &g_conf)
	}
	if g_conf.WS.Timeout < 5 {
		g_conf.WS.Timeout = 5
	}
}

func Conf() *conf {
	return g_conf
}
