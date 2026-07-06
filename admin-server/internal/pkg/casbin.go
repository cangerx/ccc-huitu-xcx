package pkg

import (
	"embed"

	"github.com/casbin/casbin/v3"
	"github.com/casbin/casbin/v3/model"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"
)

//go:embed casbin_model.conf
var casbinFS embed.FS

// NewCasbinEnforcer 基于 GORM 复用已有连接，策略表自动建在同一个数据库里
func NewCasbinEnforcer(db *gorm.DB) (*casbin.Enforcer, error) {
	adapterDB := db
	if db != nil && db.Dialector.Name() == "mysql" {
		adapterDB = db.Session(&gorm.Session{})
		gormadapter.TurnOffAutoMigrate(adapterDB)
	}

	adapter, err := gormadapter.NewAdapterByDBUseTableName(adapterDB, "", "sys_casbin_rule")
	if err != nil {
		return nil, err
	}

	confBytes, err := casbinFS.ReadFile("casbin_model.conf")
	if err != nil {
		return nil, err
	}
	m, err := model.NewModelFromString(string(confBytes))
	if err != nil {
		return nil, err
	}

	enforcer, err := casbin.NewEnforcer(m, adapter)
	if err != nil {
		return nil, err
	}
	return enforcer, nil
}
