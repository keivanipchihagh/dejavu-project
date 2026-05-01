package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests verify the handler/repo seam — the user_id passed in
// becomes the user_id used in the WHERE clause. The actual SQL
// scoping is exercised end-to-end against Postgres in the e2e suite;
// here we just make sure the wiring doesn't lose the id on the way
// down to the repo. (A regression here is exactly how a frontend bug
// could end up returning another user's data.)

func TestBacktestList_PassesUserIdToRepo(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	const userA int32 = 1
	const userB int32 = 2

	ts.backtestRepo.EXPECT().List(ctx, userA).Return([]models.Backtest{{Id: uuid.New(), UserId: userA}}, nil).Times(1)
	ts.backtestRepo.EXPECT().List(ctx, userB).Return([]models.Backtest{}, nil).Times(1)

	a, err := ts.handler.ListBacktests(ctx, userA)
	require.NoError(t, err)
	assert.Len(t, a, 1)
	assert.Equal(t, userA, a[0].UserId)

	b, err := ts.handler.ListBacktests(ctx, userB)
	require.NoError(t, err)
	assert.Empty(t, b)
}

func TestBacktestGet_PassesUserIdToRepo(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	id := uuid.New()
	ts.backtestRepo.EXPECT().Get(ctx, id, int32(7)).Return(&models.Backtest{Id: id, UserId: 7}, nil).Times(1)

	bt, err := ts.handler.GetBacktest(ctx, id, 7)
	require.NoError(t, err)
	assert.Equal(t, id, bt.Id)
	assert.Equal(t, int32(7), bt.UserId)
}

func TestBacktestDelete_PassesUserIdToRepo(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	id := uuid.New()
	// Must include userId in the call. If a future refactor drops it,
	// the mock won't match and this test catches the regression.
	ts.backtestRepo.EXPECT().Delete(ctx, id, int32(11)).Return(nil).Times(1)

	require.NoError(t, ts.handler.DeleteBacktest(ctx, id, 11))
}

func TestAlertList_PassesUserIdToRepo(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	ts.alertRepo.EXPECT().List(ctx, int32(3), (*bool)(nil)).Return([]models.Alert{{UserId: 3}}, nil).Times(1)

	out, err := ts.handler.ListAlerts(ctx, 3, nil)
	require.NoError(t, err)
	require.Len(t, out, 1)
	assert.Equal(t, int32(3), out[0].UserId)
}

func TestAlertUpdate_RejectsCrossUserUpdate(t *testing.T) {
	// User 5 tries to update an alert that belongs to user 6.
	// The handler reloads the row scoped to user 5 first; the repo
	// returns nil → handler returns ErrAlertNotFound. The Update is
	// never called.
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	id := uuid.New()
	ts.alertRepo.EXPECT().Get(ctx, id, int32(5)).Return(nil, nil).Times(1)
	// Note: no Update call expected.

	_, err := ts.handler.UpdateAlert(ctx, 5, models.Alert{Id: id, UserId: 6})
	require.Error(t, err)
}
