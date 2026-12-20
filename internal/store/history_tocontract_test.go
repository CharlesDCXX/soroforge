package store_test

import (
	"testing"
	"time"

	"github.com/soroworks/soroforge/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSnapshotContractToContract(t *testing.T) {
	t.Parallel()

	created := time.Date(2026, 1, 2, 3, 4, 5, 123456000, time.UTC)
	updated := time.Date(2026, 2, 3, 4, 5, 6, 654321000, time.UTC)

	tests := []struct {
		name            string
		input           store.SnapshotContract
		want            store.Contract
		wantValidateErr string
	}{
		{
			name: "happy path preserves every field and validates",
			input: store.SnapshotContract{
				ID:              42,
				Alias:           "counter",
				Network:         "testnet",
				ContractID:      "CCLV77FYLRJMBGTILTKVIM76SI6JY56H7KTT47HE26UF4F265UYRDSR4",
				CurrentWasmHash: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
				CreatedAt:       created,
				UpdatedAt:       updated,
			},
			want: store.Contract{
				ID:              42,
				Alias:           "counter",
				Network:         "testnet",
				ContractID:      "CCLV77FYLRJMBGTILTKVIM76SI6JY56H7KTT47HE26UF4F265UYRDSR4",
				CurrentWasmHash: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
				CreatedAt:       created,
				UpdatedAt:       updated,
			},
		},
		{
			name: "error path missing alias fails Validate",
			input: store.SnapshotContract{
				ID:              1,
				Network:         "testnet",
				ContractID:      "CTEST",
				CurrentWasmHash: "aaaa",
				CreatedAt:       created,
				UpdatedAt:       updated,
			},
			want: store.Contract{
				ID:              1,
				Network:         "testnet",
				ContractID:      "CTEST",
				CurrentWasmHash: "aaaa",
				CreatedAt:       created,
				UpdatedAt:       updated,
			},
			wantValidateErr: "alias is required",
		},
		{
			name: "error path missing network fails Validate",
			input: store.SnapshotContract{
				ID:              2,
				Alias:           "counter",
				ContractID:      "CTEST",
				CurrentWasmHash: "aaaa",
				CreatedAt:       created,
				UpdatedAt:       updated,
			},
			want: store.Contract{
				ID:              2,
				Alias:           "counter",
				ContractID:      "CTEST",
				CurrentWasmHash: "aaaa",
				CreatedAt:       created,
				UpdatedAt:       updated,
			},
			wantValidateErr: "network is required",
		},
		{
			name: "error path missing contract id fails Validate",
			input: store.SnapshotContract{
				ID:              3,
				Alias:           "counter",
				Network:         "testnet",
				CurrentWasmHash: "aaaa",
				CreatedAt:       created,
				UpdatedAt:       updated,
			},
			want: store.Contract{
				ID:              3,
				Alias:           "counter",
				Network:         "testnet",
				CurrentWasmHash: "aaaa",
				CreatedAt:       created,
				UpdatedAt:       updated,
			},
			wantValidateErr: "contract_id is required",
		},
		{
			name: "error path missing wasm hash fails Validate",
			input: store.SnapshotContract{
				ID:         4,
				Alias:      "counter",
				Network:    "testnet",
				ContractID: "CTEST",
				CreatedAt:  created,
				UpdatedAt:  updated,
			},
			want: store.Contract{
				ID:         4,
				Alias:      "counter",
				Network:    "testnet",
				ContractID: "CTEST",
				CreatedAt:  created,
				UpdatedAt:  updated,
			},
			wantValidateErr: "current_wasm_hash is required",
		},
		{
			name:            "zero value produces zero contract and fails Validate",
			input:           store.SnapshotContract{},
			want:            store.Contract{},
			wantValidateErr: "alias is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.input.ToContract()
			assert.Equal(t, tt.want, got)
			assert.Nil(t, got.UntrackedAt)

			err := got.Validate()
			if tt.wantValidateErr != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, tt.wantValidateErr)
				return
			}
			require.NoError(t, err)
		})
	}
}
