package daemon

import (
	"log/slog"

	"github.com/bigelle/meshok/internal/config"
	"github.com/bigelle/meshok/internal/state"
	"gorm.io/gorm"
)

type Deps struct {
	Cfg   *config.Config
	Db    *gorm.DB
	Log   *slog.Logger
	State *state.StateLoader
}
