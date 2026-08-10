package auth

import (
	"net/http"

    "reflect"
    "testing"
)

func TestValidGetAPIKey(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "ApiKey my-secret-api-key")
    key, err := GetAPIKey(headers)
    want := "my-secret-api-key"
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !reflect.DeepEqual(want, key) {
         t.Fatalf("expected: %v, got: %v", want, key)
    }
}



func TestValidBasicGetAPIKey(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Basic my-secret-api-key")
    key, err := GetAPIKey(headers)
    want := "my-secret-api-key"
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !reflect.DeepEqual(want, key) {
         t.Fatalf("expected: %v, got: %v", want, key)
    }
}

func TestInvalidGetAPIKey(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer my-secret-api-key")
    _, err := GetAPIKey(headers)
    if err == nil {
        t.Fatalf("expected an error, got nil")
    }
}

func TestMissingGetAPIKey(t *testing.T) {
	headers := http.Header{}
    _, err := GetAPIKey(headers)
    if err == nil {
        t.Fatalf("expected an error, got nil")
    }
}

func TestInvalidStringGetAPIKey(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "random string")
    _, err := GetAPIKey(headers)
    if err == nil {
        t.Fatalf("expected an error, got nil")
    }
}