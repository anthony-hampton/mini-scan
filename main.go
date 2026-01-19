package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

type Transaction struct {
	ID                 int    `json:"id"`
	Amount             int    `json:"amount"`
	MessageType        string `json:"conversation_type"`
	CreatedAt          string `json:"created_at"`
	TransactionID      int    `json:"transaction_id"`
	PAN                string `json:"pan"`
	TransactionCategory string `json:"transaction_category"`
	PostedTimeStamp    string `json:"posted_timestamp"`
	TransactionType    string `json:"transaction_type"`
	SendingAccount     int    `json:"sending_account"`
	ReceivingAccount   int    `json:"receiving_account"`
	TransactionNote    string `json:"transaction_note"`
}

var transactions []Transaction

// maskPAN returns a masked version of the PAN showing only the last 4 digits
func maskPAN(pan string) string {
	if len(pan) <= 4 {
		return pan
	}
	lastFour := pan[len(pan)-4:]
	return strings.Repeat("*", len(pan)-4) + lastFour
}

// maskTransactionPANs applies masking to all PANs in the transaction slice
func maskTransactionPANs(txns []Transaction) []Transaction {
	masked := make([]Transaction, len(txns))
	for i, txn := range txns {
		masked[i] = txn
		masked[i].PAN = maskPAN(txn.PAN)
	}
	return masked
}

func loadTransactions(filename string) error {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("failed to read transactions file: %w", err)
	}

	if err := json.Unmarshal(data, &transactions); err != nil {
		return fmt.Errorf("failed to parse transactions JSON: %w", err)
	}

	return nil
}

func GetTransactions(w http.ResponseWriter, r *http.Request) {
	masked := maskTransactionPANs(transactions)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(masked); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func GetTransactionsSorted(w http.ResponseWriter, r *http.Request) {
	// Create a copy to avoid modifying the original slice
	sorted := make([]Transaction, len(transactions))
	copy(sorted, transactions)

	// Sort by posted_timestamp descending
	sort.Slice(sorted, func(i, j int) bool {
		timeI, errI := time.Parse(time.RFC3339, sorted[i].PostedTimeStamp)
		timeJ, errJ := time.Parse(time.RFC3339, sorted[j].PostedTimeStamp)
		
		// Handle parse errors - put invalid timestamps at the end
		if errI != nil {
			return false
		}
		if errJ != nil {
			return true
		}
		
		return timeI.After(timeJ)
	})

	masked := maskTransactionPANs(sorted)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(masked); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func main() {
	transactionsFile := flag.String("transactions", "transactions.json", "path to transactions JSON file")
	flag.Parse()

	if err := loadTransactions(*transactionsFile); err != nil {
		log.Fatalf("Error loading transactions: %v", err)
	}

	router := mux.NewRouter().StrictSlash(true)
	router.HandleFunc("/transactions", GetTransactions).Methods("GET")
	router.HandleFunc("/transactions/sorted", GetTransactionsSorted).Methods("GET")

	fmt.Println("Serving transactions on port 8000")
	log.Fatal(http.ListenAndServe(":8000", router))
}
