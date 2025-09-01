package Loader

import (
	"os"

	"github.com/FACELESS-GOD/DailyTaskManager/Helper"
)

type Loader struct {
	DBConn  string
	RDBConn string
}

func (Load *Loader) LoadConfig(EnvType string) {

	switch EnvType {
	case Helper.EnvTypeClient:
		Load.DBConn = os.Getenv(Helper.DB_Client)
		Load.RDBConn = os.Getenv(Helper.RDB_Client)

	case Helper.EnvTypePROD:
		Load.DBConn = os.Getenv(Helper.DB_PROD)
		Load.RDBConn = os.Getenv(Helper.RDB_PROD)
	}

}
