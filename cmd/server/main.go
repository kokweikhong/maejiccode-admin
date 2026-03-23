package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/kokweikhong/maejiccode-admin/internal/pocketbase"
)

func main() {
	// Initialize the PocketBase client
	pb := pocketbase.NewClient("http://localhost:8090", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJjb2xsZWN0aW9uSWQiOiJfcGJfdXNlcnNfYXV0aF8iLCJleHAiOjE3NzQ4NTkyMTMsImlkIjoic2pma2VzdTdsYW1tdXIxIiwicmVmcmVzaGFibGUiOmZhbHNlLCJ0eXBlIjoiYXV0aCJ9.KkI4mTRJgsdp0ASs45crmSmb4EPh5ds9FRB6W7mFKCU")

	// Use pbClient to interact with the PocketBase API
	// For example, you can create a new record, fetch data, etc.
	// fetch user data
	req, _ := http.NewRequest("GET", pb.BaseURL+"/api/collections/invoices/records", nil)
	req.Header.Set("Authorization", "Bearer "+pb.APIKey)

	resp, err := pb.Client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Fatal(err)
	}
	log.Printf("Response: %+v\n", result)

}