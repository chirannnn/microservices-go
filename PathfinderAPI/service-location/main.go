package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "math/rand"
    "time"
)

func main() {
    rand.Seed(time.Now().UnixNano())

    locations := []string{
        "Enchanted Forest",
        "Abandoned Castle",
        "Floating Island",
        "Mystic Cave",
        "Crystal Lake",
    }

    http.HandleFunc("/location", func(w http.ResponseWriter, r *http.Request) {
        loc := locations[rand.Intn(len(locations))]
        json.NewEncoder(w).Encode(map[string]string{"location": loc})
    })

    fmt.Println("Location Service running on port 8081")
    http.ListenAndServe(":8081", nil)
}
