package transfer

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateTransferRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "invalid source account UUID",
			body: `{"from_account_id":"invalid","to_account_id":"719c5c1c-be33-4b3b-aa9d-4a5840385aff","amount":1}`,
		},
		{
			name: "non-positive amount",
			body: `{"from_account_id":"719c5c1c-be33-4b3b-aa9d-4a5840385aff","to_account_id":"7c55e88f-5785-42ed-a26c-2a55778ef7e0","amount":0}`,
		},
		{
			name: "same source and destination",
			body: `{"from_account_id":"719c5c1c-be33-4b3b-aa9d-4a5840385aff","to_account_id":"719c5c1c-be33-4b3b-aa9d-4a5840385aff","amount":1}`,
		},
	}

	handler := NewHandler(nil)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/api/v1/transfers", strings.NewReader(tt.body))
			response := httptest.NewRecorder()

			handler.CreateTransfer(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
			}
		})
	}
}
