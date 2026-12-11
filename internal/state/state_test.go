package state

import (
	"context"
	"errors"
	"testing"

	"github.com/bigelle/meshok/internal/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	values []database.StateValue
	stored []database.StateValue
	getErr error
	putErr error
}

func (f *fakeStore) GetAllStateValues(context.Context) ([]database.StateValue, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.values, nil
}

func (f *fakeStore) StoreStateValue(_ context.Context, sv database.StateValue) error {
	if f.putErr != nil {
		return f.putErr
	}
	f.stored = append(f.stored, sv)
	return nil
}

func TestLoadStateExistingID(t *testing.T) {
	store := &fakeStore{
		values: []database.StateValue{{Key: "device_id", Value: "device-1"}},
	}

	st, err := LoadState(context.Background(), store)
	require.NoError(t, err)
	assert.Equal(t, "device-1", st.DeviceID)
	assert.Empty(t, store.stored)
}

func TestLoadStateGeneratesMissingID(t *testing.T) {
	store := &fakeStore{}

	st, err := LoadState(context.Background(), store)
	require.NoError(t, err)
	require.NotEmpty(t, st.DeviceID)
	require.Len(t, store.stored, 1)
	assert.Equal(t, database.StateValue{Key: "device_id", Value: st.DeviceID}, store.stored[0])
}

func TestLoadStateReadError(t *testing.T) {
	store := &fakeStore{getErr: errors.New("boom")}

	_, err := LoadState(context.Background(), store)
	require.Error(t, err)
}

func TestLoadStateWriteError(t *testing.T) {
	store := &fakeStore{putErr: errors.New("boom")}

	_, err := LoadState(context.Background(), store)
	require.Error(t, err)
}

func TestLoadStateNilStore(t *testing.T) {
	_, err := LoadState(context.Background(), nil)
	require.Error(t, err)
}
