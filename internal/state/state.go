package state

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/bigelle/meshok/internal/database"
	"github.com/bigelle/meshok/internal/identity"
)

type State struct {
	DeviceID string
}

type StateStore interface {
	GetAllStateValues(context.Context) ([]database.StateValue, error)
	StoreStateValue(context.Context, database.StateValue) error
}

// LoadState reads the persisted state and returns it. Missing required
// values are generated and stored.
func LoadState(ctx context.Context, store StateStore) (*State, error) {
	if store == nil {
		return nil, errors.New("state store is nil")
	}

	values, err := store.GetAllStateValues(ctx)
	if err != nil {
		return nil, err
	}

	st := &State{}
	for _, v := range values {
		switch v.Key {
		case "device_id":
			st.DeviceID = v.Value
		default:
			slog.Default().Warn("unknown state field", "key", v.Key)
		}
	}

	if st.DeviceID == "" {
		st.DeviceID = identity.GenerateRandomDeviceID()

		wctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()

		if err := store.StoreStateValue(wctx, database.StateValue{
			Key:   "device_id",
			Value: st.DeviceID,
		}); err != nil {
			return nil, err
		}
	}

	return st, nil
}
