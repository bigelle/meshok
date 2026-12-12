package daemon

import (
	"github.com/bigelle/meshok/internal/config"
	"github.com/bigelle/meshok/internal/database"
	"github.com/bigelle/meshok/internal/state"
)

type Deps struct {
	Cfg   *config.Config
	DB    *database.Store
	State *state.State
}
