package handler

import (
	"testing"

	"github.com/dejavu-project/services/artemis/pkg"
	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestRegister_Success(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	ts.userRepo.EXPECT().GetByEmail(ctx, "test@example.com").Return(nil, nil)
	ts.userRepo.EXPECT().Create(ctx, gomock.Any()).Return(nil)

	err := ts.handler.Register(ctx, "John", "Doe", "test@example.com", "password123")
	assert.NoError(t, err)
}

func TestRegister_EmailExists(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	existing := &models.User{Id: 1, Email: "test@example.com"}
	ts.userRepo.EXPECT().GetByEmail(ctx, "test@example.com").Return(existing, nil)

	err := ts.handler.Register(ctx, "John", "Doe", "test@example.com", "password123")
	assert.ErrorIs(t, err, pkg.ErrAuthEmailExists)
}

func TestLogin_Success(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	hash, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := &models.User{Id: 1, Email: "test@example.com", PasswordHash: string(hash)}
	ts.userRepo.EXPECT().GetByEmail(ctx, "test@example.com").Return(user, nil)

	result, err := ts.handler.Login(ctx, "test@example.com", "password123")
	assert.NoError(t, err)
	assert.Equal(t, int32(1), result.Id)
}

func TestLogin_InvalidCredentials(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	ts.userRepo.EXPECT().GetByEmail(ctx, "test@example.com").Return(nil, nil)

	_, err := ts.handler.Login(ctx, "test@example.com", "password123")
	assert.ErrorIs(t, err, pkg.ErrAuthInvalidCredentials)
}

func TestLogin_WrongPassword(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	hash, _ := bcrypt.GenerateFromPassword([]byte("correctpassword"), bcrypt.DefaultCost)
	user := &models.User{Id: 1, Email: "test@example.com", PasswordHash: string(hash)}
	ts.userRepo.EXPECT().GetByEmail(ctx, "test@example.com").Return(user, nil)

	_, err := ts.handler.Login(ctx, "test@example.com", "wrongpassword")
	assert.ErrorIs(t, err, pkg.ErrAuthInvalidCredentials)
}

// ----- email normalization (case + whitespace) -----

func TestRegister_NormalizesEmail_LowercaseAndTrim(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	// User submits a mixed-case email with surrounding whitespace; the
	// repo must see the canonical form so duplicate detection works
	// across casing variants and "Foo@…" / "foo@…" collide as one.
	ts.userRepo.EXPECT().GetByEmail(ctx, "test@example.com").Return(nil, nil)
	ts.userRepo.EXPECT().Create(ctx, gomock.Any()).
		DoAndReturn(func(_ any, u models.User) error {
			assert.Equal(t, "test@example.com", u.Email,
				"persisted user must carry the normalized email")
			return nil
		})

	err := ts.handler.Register(ctx, "Test", "User", "  TEST@Example.COM  ", "P@ssw0rd!")
	require.NoError(t, err)
}

func TestLogin_NormalizesEmail_BeforeLookup(t *testing.T) {
	ts := setupHandlerTestSuite(t)
	defer ts.teardown()
	ctx := getTestContext()

	hash, _ := bcrypt.GenerateFromPassword([]byte("P@ssw0rd!"), bcrypt.MinCost)
	user := &models.User{Id: 1, Email: "test@example.com", PasswordHash: string(hash)}
	ts.userRepo.EXPECT().GetByEmail(ctx, "test@example.com").Return(user, nil)

	got, err := ts.handler.Login(ctx, " TEST@Example.COM ", "P@ssw0rd!")
	require.NoError(t, err)
	assert.Equal(t, int32(1), got.Id)
}
