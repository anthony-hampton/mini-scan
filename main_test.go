package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMaskPAN(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "standard PAN",
			input:    "4080230386144446",
			expected: "************4446",
		},
		{
			name:     "short PAN",
			input:    "4446",
			expected: "4446",
		},
		{
			name:     "very short PAN",
			input:    "12",
			expected: "12",
		},
		{
			name:     "empty PAN",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maskPAN(tt.input)
			if result != tt.expected {
				t.Errorf("maskPAN(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestMaskTransactionPANs(t *testing.T) {
	txns := []Transaction{
		{PAN: "4080230386144446", ID: 1},
		{PAN: "5166697943434128", ID: 2},
	}

	masked := maskTransactionPANs(txns)

	if len(masked) != len(txns) {
		t.Fatalf("expected %d transactions, got %d", len(txns), len(masked))
	}

	if !strings.HasSuffix(masked[0].PAN, "4446") {
		t.Errorf("expected PAN to end with 4446, got %s", masked[0].PAN)
	}

	if !strings.HasPrefix(masked[0].PAN, "*") {
		t.Errorf("expected PAN to start with *, got %s", masked[0].PAN)
	}

	// Make sure other fields are preserved
	if masked[0].ID != 1 {
		t.Errorf("expected ID to be preserved, got %d", masked[0].ID)
	}
}

func TestGetTransactions(t *testing.T) {
	// Set up test data
	transactions = []Transaction{
		{ID: 1, PAN: "4080230386144446", Amount: 200},
		{ID: 2, PAN: "5166697943434128", Amount: 499},
	}

	req := httptest.NewRequest("GET", "/transactions", nil)
	w := httptest.NewRecorder()

	GetTransactions(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var result []Transaction
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("expected 2 transactions, got %d", len(result))
	}

	// Check that PANs are masked
	if !strings.HasSuffix(result[0].PAN, "4446") {
		t.Errorf("expected masked PAN ending with 4446, got %s", result[0].PAN)
	}

	if !strings.HasPrefix(result[0].PAN, "*") {
		t.Errorf("expected masked PAN starting with *, got %s", result[0].PAN)
	}
}

func TestGetTransactionsSorted(t *testing.T) {
	// Set up test data with different timestamps
	transactions = []Transaction{
		{ID: 1, PAN: "4080230386144446", PostedTimeStamp: "2020-06-11T19:11:24+00:00"},
		{ID: 2, PAN: "5166697943434128", PostedTimeStamp: "2020-06-21T20:11:24+00:00"},
		{ID: 3, PAN: "5488452462266852", PostedTimeStamp: "2020-06-09T11:11:24+00:00"},
	}

	req := httptest.NewRequest("GET", "/transactions/sorted", nil)
	w := httptest.NewRecorder()

	GetTransactionsSorted(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var result []Transaction
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(result) != 3 {
		t.Fatalf("expected 3 transactions, got %d", len(result))
	}

	// Verify descending order (most recent first)
	prevTime, _ := time.Parse(time.RFC3339, result[0].PostedTimeStamp)
	for i := 1; i < len(result); i++ {
		currTime, err := time.Parse(time.RFC3339, result[i].PostedTimeStamp)
		if err != nil {
			t.Errorf("invalid timestamp at index %d: %v", i, err)
			continue
		}
		if currTime.After(prevTime) {
			t.Errorf("transactions not sorted correctly: %s should come before %s",
				result[i-1].PostedTimeStamp, result[i].PostedTimeStamp)
		}
		prevTime = currTime
	}

	// Check that PANs are masked
	if !strings.HasPrefix(result[0].PAN, "*") {
		t.Errorf("expected masked PAN, got %s", result[0].PAN)
	}
}

func TestLoadTransactions(t *testing.T) {
	// Create a temporary JSON file for testing
	tmpfile, err := os.CreateTemp("", "test-transactions-*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	testData := `[
		{
			"id": 1,
			"amount": 100,
			"conversation_type": "Debit",
			"created_at": "2020-06-11T19:11:24+00:00",
			"transaction_id": 10,
			"pan": "4080230386144446",
			"transaction_category": "Grocery",
			"posted_timestamp": "2020-06-11T19:11:24+00:00",
			"transaction_type": "POS",
			"sending_account": 39203,
			"receiving_account": 993020,
			"transaction_note": "Test transaction"
		}
	]`

	if _, err := tmpfile.WriteString(testData); err != nil {
		t.Fatalf("failed to write test data: %v", err)
	}
	tmpfile.Close()

	// Reset global transactions slice
	oldTransactions := transactions
	defer func() { transactions = oldTransactions }()

	if err := loadTransactions(tmpfile.Name()); err != nil {
		t.Fatalf("loadTransactions failed: %v", err)
	}

	if len(transactions) != 1 {
		t.Errorf("expected 1 transaction, got %d", len(transactions))
	}

	if transactions[0].ID != 1 {
		t.Errorf("expected ID 1, got %d", transactions[0].ID)
	}

	if transactions[0].PAN != "4080230386144446" {
		t.Errorf("expected PAN 4080230386144446, got %s", transactions[0].PAN)
	}
}
