package config

import (
	"time"

	"github.com/IceWhaleTech/CasaOS-Common/utils/constants"
)

type CommonModel struct {
	RuntimePath       string
	ConfigurationPath string
}

var CommonInfo = &CommonModel{
	RuntimePath:       constants.DefaultRuntimePath,
	ConfigurationPath: "/DATA/AppData/zima_cron.conf.json",
}

type ConfiguredTask struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Command  string        `json:"command"`
	Type     string        `json:"type"`
	Interval time.Duration `json:"interval_ms"`
	CronExpr string        `json:"cron_expr"`
	Status   string        `json:"status"`
}
