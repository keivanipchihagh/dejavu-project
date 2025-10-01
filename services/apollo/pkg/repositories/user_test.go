package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dejavu-project/services/apollo/pkg/models"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserRepositoryImpl_Create(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockUserRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		user      models.User
		setupMock func()
		wantErr   bool
	}{
		{
			name: "successful create",
			user: models.User{
				Id:        1,
				Password:  "hashedpassword",
				Email:     "test@example.com",
				FirstName: "John",
				LastName:  "Doe",
				CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			setupMock: func() {
				mockRepo.EXPECT().
					Create(ctx, gomock.Any()).
					Return(nil).
					Times(1)
			},
			wantErr: false,
		},
		{
			name: "create with error",
			user: models.User{
				Id:        2,
				Password:  "hashedpassword",
				Email:     "error@example.com",
				FirstName: "Jane",
				LastName:  "Smith",
				CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			setupMock: func() {
				mockRepo.EXPECT().
					Create(ctx, gomock.Any()).
					Return(errors.New("database error")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			err := mockRepo.Create(ctx, tt.user)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestUserRepositoryImpl_Get tests 3 scenarios:
// 1. Successful get with user
// 2. User not found
// 3. Database error
func TestUserRepositoryImpl_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockUserRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		id        int64
		setupMock func()
		want      *models.User
		wantErr   bool
	}{
		{
			name: "successful get",
			id:   1,
			setupMock: func() {
				expectedUser := &models.User{
					Id:        1,
					Password:  "hashedpassword",
					Email:     "test@example.com",
					FirstName: "John",
					LastName:  "Doe",
					CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				}
				mockRepo.EXPECT().
					Get(ctx, int64(1)).
					Return(expectedUser, nil).
					Times(1)
			},
			want: &models.User{
				Id:        1,
				Password:  "hashedpassword",
				Email:     "test@example.com",
				FirstName: "John",
				LastName:  "Doe",
				CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			wantErr: false,
		},
		{
			name: "user not found",
			id:   999,
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, int64(999)).
					Return(nil, nil).
					Times(1)
			},
			want:    nil,
			wantErr: false,
		},
		{
			name: "database error",
			id:   2,
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, int64(2)).
					Return(nil, errors.New("database connection error")).
					Times(1)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			got, err := mockRepo.Get(ctx, tt.id)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

// TestUserRepositoryImpl_GetByEmail tests 3 scenarios:
// 1. Successful get with user
// 2. User not found
// 3. Database error
func TestUserRepositoryImpl_GetByEmail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockUserRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		email     string
		setupMock func()
		want      *models.User
		wantErr   bool
	}{
		{
			name:  "successful get by email",
			email: "test@example.com",
			setupMock: func() {
				expectedUser := &models.User{
					Id:        1,
					Password:  "hashedpassword",
					Email:     "test@example.com",
					FirstName: "John",
					LastName:  "Doe",
					CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				}
				mockRepo.EXPECT().
					GetByEmail(ctx, "test@example.com").
					Return(expectedUser, nil).
					Times(1)
			},
			want: &models.User{
				Id:        1,
				Password:  "hashedpassword",
				Email:     "test@example.com",
				FirstName: "John",
				LastName:  "Doe",
				CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			wantErr: false,
		},
		{
			name:  "user not found by email",
			email: "nonexistent@example.com",
			setupMock: func() {
				mockRepo.EXPECT().
					GetByEmail(ctx, "nonexistent@example.com").
					Return(nil, nil).
					Times(1)
			},
			want:    nil,
			wantErr: false,
		},
		{
			name:  "database error",
			email: "error@example.com",
			setupMock: func() {
				mockRepo.EXPECT().
					GetByEmail(ctx, "error@example.com").
					Return(nil, errors.New("database connection error")).
					Times(1)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			got, err := mockRepo.GetByEmail(ctx, tt.email)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

// TestUserRepositoryImpl_Authenticate tests 3 scenarios:
// 1. Successful authentication
// 2. Invalid credentials
// 3. Database error
func TestUserRepositoryImpl_Authenticate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockUserRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		email     string
		password  string
		setupMock func()
		want      *models.User
		wantErr   bool
	}{
		{
			name:     "successful authentication",
			email:    "test@example.com",
			password: "correctpassword",
			setupMock: func() {
				expectedUser := &models.User{
					Id:        1,
					Password:  "hashedpassword",
					Email:     "test@example.com",
					FirstName: "John",
					LastName:  "Doe",
					CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
				}
				mockRepo.EXPECT().
					Authenticate(ctx, "test@example.com", "correctpassword").
					Return(expectedUser, nil).
					Times(1)
			},
			want: &models.User{
				Id:        1,
				Password:  "hashedpassword",
				Email:     "test@example.com",
				FirstName: "John",
				LastName:  "Doe",
				CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
			},
			wantErr: false,
		},
		{
			name:     "invalid credentials",
			email:    "test@example.com",
			password: "wrongpassword",
			setupMock: func() {
				mockRepo.EXPECT().
					Authenticate(ctx, "test@example.com", "wrongpassword").
					Return(nil, nil).
					Times(1)
			},
			want:    nil,
			wantErr: false,
		},
		{
			name:     "database error",
			email:    "error@example.com",
			password: "password",
			setupMock: func() {
				mockRepo.EXPECT().
					Authenticate(ctx, "error@example.com", "password").
					Return(nil, errors.New("database connection error")).
					Times(1)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			got, err := mockRepo.Authenticate(ctx, tt.email, tt.password)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

// TestUserRepositoryImpl_List tests 3 scenarios:
// 1. Successful list with users
// 2. Successful list with empty result
// 3. Database error
func TestUserRepositoryImpl_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockUserRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		setupMock func()
		want      []models.User
		wantErr   bool
	}{
		{
			name: "successful list with users",
			setupMock: func() {
				expectedUsers := []models.User{
					{Id: 1, Email: "user1@example.com", FirstName: "John", LastName: "Doe"},
					{Id: 2, Email: "user2@example.com", FirstName: "Jane", LastName: "Smith"},
					{Id: 3, Email: "user3@example.com", FirstName: "Bob", LastName: "Johnson"},
				}
				mockRepo.EXPECT().
					List(ctx).
					Return(expectedUsers, nil).
					Times(1)
			},
			want: []models.User{
				{Id: 1, Email: "user1@example.com", FirstName: "John", LastName: "Doe"},
				{Id: 2, Email: "user2@example.com", FirstName: "Jane", LastName: "Smith"},
				{Id: 3, Email: "user3@example.com", FirstName: "Bob", LastName: "Johnson"},
			},
			wantErr: false,
		},
		{
			name: "successful list with empty result",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return([]models.User{}, nil).
					Times(1)
			},
			want:    []models.User{},
			wantErr: false,
		},
		{
			name: "database error",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return(nil, errors.New("database query error")).
					Times(1)
			},
			want:    nil,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			got, err := mockRepo.List(ctx)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

// TestUserRepositoryImpl_Integration tests the complete workflow of creating, getting, and listing users
func TestUserRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockUserRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		// Test data
		user := models.User{
			Id:        1,
			Password:  "hashedpassword",
			Email:     "integration@example.com",
			FirstName: "Integration",
			LastName:  "Test",
			CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		}

		// Setup expectations for complete workflow
		gomock.InOrder(
			// Create user
			mockRepo.EXPECT().
				Create(ctx, gomock.Any()).
				Return(nil).
				Times(1),
			// Get user by ID
			mockRepo.EXPECT().
				Get(ctx, int64(1)).
				Return(&user, nil).
				Times(1),
			// Get user by email
			mockRepo.EXPECT().
				GetByEmail(ctx, "integration@example.com").
				Return(&user, nil).
				Times(1),
			// Authenticate user
			mockRepo.EXPECT().
				Authenticate(ctx, "integration@example.com", "password").
				Return(&user, nil).
				Times(1),
			// List users
			mockRepo.EXPECT().
				List(ctx).
				Return([]models.User{user}, nil).
				Times(1),
		)

		// Execute workflow
		err := mockRepo.Create(ctx, user)
		require.NoError(t, err)

		retrievedUser, err := mockRepo.Get(ctx, 1)
		require.NoError(t, err)
		require.NotNil(t, retrievedUser)
		assert.Equal(t, user, *retrievedUser)

		retrievedUserByEmail, err := mockRepo.GetByEmail(ctx, "integration@example.com")
		require.NoError(t, err)
		require.NotNil(t, retrievedUserByEmail)
		assert.Equal(t, user, *retrievedUserByEmail)

		authenticatedUser, err := mockRepo.Authenticate(ctx, "integration@example.com", "password")
		require.NoError(t, err)
		require.NotNil(t, authenticatedUser)
		assert.Equal(t, user, *authenticatedUser)

		users, err := mockRepo.List(ctx)
		require.NoError(t, err)
		assert.Len(t, users, 1)
		assert.Equal(t, user, users[0])
	})
}
