package main

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestDownloadFile(t *testing.T) {
	// Create a mock server
	content := "Hello, World!"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(content))
	}))
	defer server.Close()

	// Temp file
	tmpFile, err := ioutil.TempFile("", "test_download")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close() // Close it so downloadFile can write to it

	// Test download
	err = downloadFile(server.URL, tmpFile.Name())
	if err != nil {
		t.Fatalf("downloadFile failed: %v", err)
	}

	// Verify content
	data, err := ioutil.ReadFile(tmpFile.Name())
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != content {
		t.Errorf("expected %q, got %q", content, string(data))
	}
}

func TestDownloadFile_NotFound(t *testing.T) {
	// Create a mock server that returns 404
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	// Temp file
	tmpFile, err := ioutil.TempFile("", "test_download_404")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	// Test download
	err = downloadFile(server.URL, tmpFile.Name())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// Error message should contain 404 or Not Found
}
