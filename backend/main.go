package main

import (
    "encoding/json"
    "log"
    "net/http"
    "time"
)

type User struct {
    Name                string `json:"name"`
    CreateDate          string `json:"createDate"`
    PasswordChangedDate string `json:"passwordChangedDate"`
    LastAccessDate      string `json:"lastAccessDate"`
    MFA                 bool   `json:"mfa"`
}

type UserResponse struct {
    User
    DaysSinceChange int `json:"daysSinceChange"`
    DaysSinceAccess int `json:"daysSinceAccess"`
}

var users = []User{
    {"Foo Bar1", "2020-10-01", "2026-12-18", "2026-12-21", true},
    {"Foo1 Bar1", "2019-09-20", "2026-12-08", "2026-11-23", false},
    {"Foo2 Bar2", "2022-02-03", "2026-11-23", "2026-12-13", false},
    {"Foo3 Bar3", "2023-03-07", "2026-11-08", "2026-10-24", true},
    {"Foo Bar4", "2018-04-08", "2026-10-24", "2026-11-13", false},
    {"Human1", "2018-04-08", "2026-09-24", "2026-12-16", true},
    {"Human2", "2018-04-08", "2026-08-25", "2026-09-24", false},
    {"Human3", "2025-04-08", "2026-12-03", "2026-12-03", true},
}

func daysSince(date string, now time.Time) (int, error) {
    parsedDate, err := time.Parse("2006-01-02", date)

    if err != nil {
        return 0, err
    }

    now = now.UTC()

    today := time.Date(
        now.Year(), now.Month(), now.Day(),
        0, 0, 0, 0, time.UTC,
    )

    return int(today.Sub(parsedDate).Hours() / 24), nil
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
    now := time.Now().UTC()

    responses := make([]UserResponse, 0, len(users))

    for _, user := range users {
        daysSinceChange, err := daysSince(
            user.PasswordChangedDate, now,
        )

        if err != nil {
            log.Println(err)
            http.Error(w, "Invalid password change date",
                http.StatusInternalServerError)
            return
        }

        daysSinceAccess, err := daysSince(
            user.LastAccessDate, now,
        )

        if err != nil {
            log.Println(err)
            http.Error(w, "Invalid last access date",
                http.StatusInternalServerError)
            return
        }

        responses = append(responses, UserResponse{
            User:            user,
            DaysSinceChange: daysSinceChange,
            DaysSinceAccess: daysSinceAccess,
        })
    }

    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("Cache-Control", "no-store")

    if err := json.NewEncoder(w).Encode(responses); err != nil {
        log.Println("Failed to encode response:", err)
    }
}

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /api/users", usersHandler)

    log.Println("Server running on port 8080")
    log.Fatal(http.ListenAndServe(":8080", mux))
}