package main

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "time"
)

func TestDaysSince(t *testing.T) {
    now := time.Date(2026, 12, 22, 15, 0, 0, 0, time.UTC)

    tests := []struct {
        name     string
        date     string
        expected int
    }{
        {"Same day", "2026-12-22", 0},
        {"Previous day", "2026-12-21", 1},
        {"Leap year", "2024-02-29", 1027},
        {"Old password", "2021-10-01", 1908},
    }

    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            result, err := daysSince(tc.date, now)

            if err != nil {
                t.Fatal(err)
            }

            if result != tc.expected {
                t.Errorf("Expected %d, got %d", tc.expected, result)
            }
        })
    }
}

func TestInvalidDate(t *testing.T) {
    _, err := daysSince("invalid-date", time.Now())

    if err == nil {
        t.Error("Expected an error for invalid date")
    }
}

func TestUsersHandler(t *testing.T) {
    request := httptest.NewRequest(
        http.MethodGet, "/api/users", nil,
    )

    recorder := httptest.NewRecorder()

    usersHandler(recorder, request)

    if recorder.Code != http.StatusOK {
        t.Fatalf("Expected status 200, got %d", recorder.Code)
    }

    if recorder.Header().Get("Content-Type") != "application/json" {
        t.Error("Expected JSON content type")
    }

    var response []UserResponse

    err := json.Unmarshal(recorder.Body.Bytes(), &response)

    if err != nil {
        t.Fatal(err)
    }

    if len(response) != 8 {
        t.Fatalf("Expected 8 users, got %d", len(response))
    }

    if response[0].Name != "Foo Bar1" {
        t.Error("Unexpected first user")
    }

    if !response[0].MFA {
        t.Error("Expected MFA to be enabled")
    }
}