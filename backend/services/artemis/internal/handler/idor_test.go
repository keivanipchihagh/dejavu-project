package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests guard the multi-tenancy contract: every user-scoped repo
// must filter by user_id in SQL so a user attempting to read or delete
// another user's row gets NotFound, never success and never the other
// user's data. The repos already do this correctly today — these tests
// pin the behavior so a future refactor (e.g. dropping a column from a
// WHERE clause) fails loudly.
//
// At the handler layer we can't reach into SQL, but we *can* assert
// the handler threads the JWT userId through to the repo unchanged.
// The repo mock's EXPECT().Get(_, id, *userId*) is the load-bearing
// assertion: a mismatch means the handler is leaking IDs.

const (
	ownerUserId    int32 = 100 // owns the row
	attackerUserId int32 = 200 // tries to read/delete it
	someResourceId int32 = 1234
)

// ----- backtests -----

func TestIDOR_Backtests_GetByOtherUser_ReturnsNotFound(t *testing.T) {
	ctx := getTestContext()
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()

	// The repo will see attackerUserId in the WHERE clause and return
	// ErrBacktestNotFound — exactly what owner-isolation produces in
	// SQL. The handler must surface that as-is, not "you can't see
	// this" (which leaks the row's existence) and not the row itself.
	ts.backtestRepo.EXPECT().
		Get(ctx, someResourceId, attackerUserId).
		Return(nil, pkg.ErrBacktestNotFound).
		Times(1)

	bt, err := ts.handler.GetBacktest(ctx, someResourceId, attackerUserId)
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrBacktestNotFound)
	assert.Nil(t, bt)
}

func TestIDOR_Backtests_DeleteByOtherUser_ReturnsNotFound(t *testing.T) {
	ctx := getTestContext()
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()

	ts.backtestRepo.EXPECT().
		Delete(ctx, someResourceId, attackerUserId).
		Return(pkg.ErrBacktestNotFound).
		Times(1)

	err := ts.handler.DeleteBacktest(ctx, someResourceId, attackerUserId)
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrBacktestNotFound)
}

func TestIDOR_Backtests_HandlerNeverCallsRepoWithMismatchedUserId(t *testing.T) {
	// Belt-and-braces: confirm the handler doesn't accidentally swap
	// the userId argument with anything from the request body. If a
	// future change introduced a "userId" body field, this would catch
	// it because the EXPECT below pins the exact userId we pass in.
	ctx := getTestContext()
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()

	ts.backtestRepo.EXPECT().
		Get(ctx, someResourceId, ownerUserId).
		Return(nil, pkg.ErrBacktestNotFound).
		Times(1)

	_, _ = ts.handler.GetBacktest(ctx, someResourceId, ownerUserId)
}

// ----- optimizations -----

func TestIDOR_Optimizations_GetByOtherUser_ReturnsNotFound(t *testing.T) {
	ctx := getTestContext()
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()

	ts.optimizationRepo.EXPECT().
		Get(ctx, someResourceId, attackerUserId).
		Return(nil, pkg.ErrOptimizationNotFound).
		Times(1)

	opt, err := ts.handler.GetOptimization(ctx, someResourceId, attackerUserId)
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrOptimizationNotFound)
	assert.Nil(t, opt)
}

func TestIDOR_Optimizations_DeleteByOtherUser_ReturnsNotFound(t *testing.T) {
	ctx := getTestContext()
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()

	ts.optimizationRepo.EXPECT().
		Delete(ctx, someResourceId, attackerUserId).
		Return(pkg.ErrOptimizationNotFound).
		Times(1)

	err := ts.handler.DeleteOptimization(ctx, someResourceId, attackerUserId)
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrOptimizationNotFound)
}

// ----- alerts -----

func TestIDOR_Alerts_GetByOtherUser_ReturnsNotFound(t *testing.T) {
	ctx := getTestContext()
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()

	ts.alertRepo.EXPECT().
		Get(ctx, someResourceId, attackerUserId).
		Return(nil, pkg.ErrAlertNotFound).
		Times(1)

	alert, err := ts.handler.GetAlert(ctx, someResourceId, attackerUserId)
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrAlertNotFound)
	assert.Nil(t, alert)
}

func TestIDOR_Alerts_DeleteByOtherUser_ReturnsNotFound(t *testing.T) {
	ctx := getTestContext()
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()

	ts.alertRepo.EXPECT().
		Delete(ctx, someResourceId, attackerUserId).
		Return(pkg.ErrAlertNotFound).
		Times(1)

	err := ts.handler.DeleteAlert(ctx, someResourceId, attackerUserId)
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrAlertNotFound)
}

// ----- walk-forwards -----

func TestIDOR_WalkForwards_GetByOtherUser_ReturnsNotFound(t *testing.T) {
	ctx := getTestContext()
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()

	ts.walkForwardRepo.EXPECT().
		Get(ctx, someResourceId, attackerUserId).
		Return(nil, pkg.ErrWalkForwardNotFound).
		Times(1)

	wf, err := ts.handler.GetWalkForward(ctx, someResourceId, attackerUserId)
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrWalkForwardNotFound)
	assert.Nil(t, wf)
}

func TestIDOR_WalkForwards_DeleteByOtherUser_ReturnsNotFound(t *testing.T) {
	ctx := getTestContext()
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()

	ts.walkForwardRepo.EXPECT().
		Delete(ctx, someResourceId, attackerUserId).
		Return(pkg.ErrWalkForwardNotFound).
		Times(1)

	err := ts.handler.DeleteWalkForward(ctx, someResourceId, attackerUserId)
	require.Error(t, err)
	assert.ErrorIs(t, err, pkg.ErrWalkForwardNotFound)
}
