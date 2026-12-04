package daemon

import (
	"github.com/bigelle/meshok/internal/config"
	"github.com/bigelle/meshok/internal/state"
	"gorm.io/gorm"
)

type Deps struct {
	Cfg   *config.Config
	Db    *gorm.DB
	State *state.State
}
