package catalog

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNewSoroVaultEdgeCases(t *testing.T) {
	t.Parallel()

	customTimeout := 5 * time.Second
	zeroClient := &http.Client{}
	customClient := &http.Client{Timeout: customTimeout}

	tests := []struct {
		name        string
		client      *http.Client
		wantSame    bool
		wantTimeout time.Duration
	}{
		{
			name:        "nil client allocates default http client with DefaultTimeout",
			client:      nil,
			wantSame:    false,
			wantTimeout: DefaultTimeout,
		},
		{
			name:        "zero-value http client is preserved without overriding timeout",
			client:      zeroClient,
			wantSame:    true,
			wantTimeout: 0,
		},
		{
			name:        "custom timeout http client is preserved as-is",
			client:      customClient,
			wantSame:    true,
			wantTimeout: customTimeout,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := NewSoroVault(tt.client)
			require.NotNil(t, v)
			require.NotNil(t, v.http)
			assert.Equal(t, tt.wantTimeout, v.http.Timeout)
			if tt.wantSame {
				assert.Same(t, tt.client, v.http)
			}
		})
	}
}

func TestNewSoroVaultUsesProvidedTransport(t *testing.T) {
	t.Parallel()

	const cid = "CCLV77FYLRJMBGTILTKVIM76SI6JY56H7KTT47HE26UF4F265UYRDSR4"

	t.Run("custom transport handles register request", func(t *testing.T) {
		t.Parallel()

		called := false
		client := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				called = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/api/contracts", r.URL.Path)
				return &http.Response{
					StatusCode: http.StatusCreated,
					Status:     "201 Created",
					Header:     make(http.Header),
					Body: io.NopCloser(strings.NewReader(
						`{"contract":{"network":"testnet"},"created":true,"changed":true,"interface":{"functions":[{}]}}`,
					)),
				}, nil
			}),
		}

		res, err := NewSoroVault(client).Register(context.Background(), "https://vault.example", cid)
		require.NoError(t, err)
		assert.True(t, called)
		assert.Equal(t, 1, res.Functions)
		assert.True(t, res.Created)
	})

	t.Run("custom transport error propagates wrapped", func(t *testing.T) {
		t.Parallel()

		sentinel := errors.New("injected transport failure")
		client := &http.Client{
			Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return nil, sentinel
			}),
		}

		res, err := NewSoroVault(client).Register(context.Background(), "https://vault.example", cid)
		require.Error(t, err)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, sentinel)
		assert.ErrorContains(t, err, "sorovault:")
	})
}
