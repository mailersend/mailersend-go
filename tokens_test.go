package mailersend_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/mailersend/mailersend-go"
	"github.com/stretchr/testify/assert"
)

func TestTokenService_CreateSendsExpiresAt(t *testing.T) {
	ms := mailersend.NewMailersend(testKey)

	client := NewTestClient(func(req *http.Request) *http.Response {
		assert.Equal(t, http.MethodPost, req.Method)
		assert.Equal(t, "https://api.mailersend.com/2026-10/token", req.URL.String())

		var body map[string]interface{}
		assert.NoError(t, json.NewDecoder(req.Body).Decode(&body))
		assert.Equal(t, "2027-01-31", body["expires_at"])

		return &http.Response{
			StatusCode: http.StatusAccepted,
			Body: io.NopCloser(bytes.NewBufferString(`{
				"data": {
					"id": "token-id",
					"accessToken": "access-token",
					"name": "token name",
					"status": "unpause",
					"created_at": "2026-12-21T00:00:00.000000Z",
					"expires_at": "2027-01-31"
				}
			}`)),
		}
	})

	ms.SetClient(client)

	options := &mailersend.CreateTokenOptions{
		Name:      "token name",
		DomainID:  "domain-id",
		Scopes:    []string{"email_full"},
		ExpiresAt: "2027-01-31",
	}

	response, _, err := ms.Token.Create(context.TODO(), options)

	assert.NoError(t, err)
	if assert.NotNil(t, response.Data.ExpiresAt) {
		assert.Equal(t, "2027-01-31", *response.Data.ExpiresAt)
	}
}

func TestTokenService_CreateOmitsEmptyExpiresAt(t *testing.T) {
	ms := mailersend.NewMailersend(testKey)

	client := NewTestClient(func(req *http.Request) *http.Response {
		var body map[string]interface{}
		assert.NoError(t, json.NewDecoder(req.Body).Decode(&body))
		assert.NotContains(t, body, "expires_at")

		return &http.Response{
			StatusCode: http.StatusAccepted,
			Body: io.NopCloser(bytes.NewBufferString(`{
				"data": {
					"id": "token-id",
					"accessToken": "access-token",
					"name": "token name",
					"status": "unpause",
					"created_at": "2026-12-21T00:00:00.000000Z",
					"expires_at": null
				}
			}`)),
		}
	})

	ms.SetClient(client)

	options := &mailersend.CreateTokenOptions{
		Name:     "token name",
		DomainID: "domain-id",
		Scopes:   []string{"email_full"},
	}

	response, _, err := ms.Token.Create(context.TODO(), options)

	assert.NoError(t, err)
	assert.Nil(t, response.Data.ExpiresAt)
}

func TestTokenService_UpdateDecodesExpiresAt(t *testing.T) {
	ms := mailersend.NewMailersend(testKey)

	client := NewTestClient(func(req *http.Request) *http.Response {
		assert.Equal(t, http.MethodPut, req.Method)
		assert.Equal(t, "https://api.mailersend.com/2026-10/token/token-id/settings", req.URL.String())

		return &http.Response{
			StatusCode: http.StatusOK,
			Body: io.NopCloser(bytes.NewBufferString(`{
				"data": {
					"id": "token-id",
					"name": "token name",
					"status": "pause",
					"created_at": "2026-12-21T00:00:00.000000Z",
					"expires_at": "2027-01-31"
				}
			}`)),
		}
	})

	ms.SetClient(client)

	options := &mailersend.UpdateTokenOptions{
		TokenID: "token-id",
		Status:  "pause",
	}

	response, _, err := ms.Token.Update(context.TODO(), options)

	assert.NoError(t, err)
	if assert.NotNil(t, response.Data.ExpiresAt) {
		assert.Equal(t, "2027-01-31", *response.Data.ExpiresAt)
	}
}
