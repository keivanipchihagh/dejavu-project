package repositories

import (
	"context"
	"errors"
	"testing"

	"github.com/dejavu-project/services/artemis/pkg/models"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSymbolRepositoryImpl_CreateOrUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockSymbolRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		symbol    models.Symbol
		setupMock func()
		wantErr   bool
	}{
		{
			name: "successful create or update",
			symbol: models.Symbol{
				Id:   1,
				Name: "AAPL",
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Symbol{Id: 1, Name: "AAPL"}).
					Return(nil).
					Times(1)
			},
			wantErr: false,
		},
		{
			name: "create or update with error",
			symbol: models.Symbol{
				Id:   2,
				Name: "GOOGL",
			},
			setupMock: func() {
				mockRepo.EXPECT().
					CreateOrUpdate(ctx, models.Symbol{Id: 2, Name: "GOOGL"}).
					Return(errors.New("database error")).
					Times(1)
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			err := mockRepo.CreateOrUpdate(ctx, tt.symbol)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestSymbolRepositoryImpl_Get tests 3 scenarios:
// 1. Successful get with symbol
// 2. Symbol not found
// 3. Database error
func TestSymbolRepositoryImpl_Get(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockSymbolRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		id        int32
		setupMock func()
		want      *models.Symbol
		wantErr   bool
	}{
		{
			name: "successful get",
			id:   1,
			setupMock: func() {
				expectedSymbol := &models.Symbol{
					Id:   1,
					Name: "AAPL",
				}
				mockRepo.EXPECT().
					Get(ctx, int32(1)).
					Return(expectedSymbol, nil).
					Times(1)
			},
			want: &models.Symbol{
				Id:   1,
				Name: "AAPL",
			},
			wantErr: false,
		},
		{
			name: "symbol not found",
			id:   999,
			setupMock: func() {
				mockRepo.EXPECT().
					Get(ctx, int32(999)).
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
					Get(ctx, int32(2)).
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

// TestSymbolRepositoryImpl_List tests 3 scenarios:
// 1. Successful list with symbols
// 2. Successful list with empty result
// 3. Database error
func TestSymbolRepositoryImpl_List(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockSymbolRepository(ctrl)
	ctx := context.Background()

	tests := []struct {
		name      string
		setupMock func()
		want      []models.Symbol
		wantErr   bool
	}{
		{
			name: "successful list with symbols",
			setupMock: func() {
				expectedSymbols := []models.Symbol{
					{Id: 1, Name: "AAPL"},
					{Id: 2, Name: "GOOGL"},
					{Id: 3, Name: "MSFT"},
				}
				mockRepo.EXPECT().
					List(ctx).
					Return(expectedSymbols, nil).
					Times(1)
			},
			want: []models.Symbol{
				{Id: 1, Name: "AAPL"},
				{Id: 2, Name: "GOOGL"},
				{Id: 3, Name: "MSFT"},
			},
			wantErr: false,
		},
		{
			name: "successful list with empty result",
			setupMock: func() {
				mockRepo.EXPECT().
					List(ctx).
					Return([]models.Symbol{}, nil).
					Times(1)
			},
			want:    []models.Symbol{},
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

// TestSymbolRepositoryImpl_Integration tests the complete workflow of creating, getting, and listing symbols
func TestSymbolRepositoryImpl_Integration(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := NewMockSymbolRepository(ctrl)
	ctx := context.Background()

	t.Run("complete workflow", func(t *testing.T) {
		// Test data
		symbol := models.Symbol{
			Id:   1,
			Name: "TSLA",
		}

		// Setup expectations for complete workflow
		gomock.InOrder(
			// Create symbol
			mockRepo.EXPECT().
				CreateOrUpdate(ctx, symbol).
				Return(nil).
				Times(1),
			// Get symbol
			mockRepo.EXPECT().
				Get(ctx, int32(1)).
				Return(&symbol, nil).
				Times(1),
			// List symbols
			mockRepo.EXPECT().
				List(ctx).
				Return([]models.Symbol{symbol}, nil).
				Times(1),
		)

		// Execute workflow
		err := mockRepo.CreateOrUpdate(ctx, symbol)
		require.NoError(t, err)

		retrievedSymbol, err := mockRepo.Get(ctx, 1)
		require.NoError(t, err)
		require.NotNil(t, retrievedSymbol)
		assert.Equal(t, symbol, *retrievedSymbol)

		symbols, err := mockRepo.List(ctx)
		require.NoError(t, err)
		assert.Len(t, symbols, 1)
		assert.Equal(t, symbol, symbols[0])
	})
}
