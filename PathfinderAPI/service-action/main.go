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

    actions := []string{
        "fight a dragon",
        "find a hidden treasure",
        "rescue a talking cat",
        "solve an ancient puzzle",
        "explore a dark dungeon",
    }

    http.HandleFunc("/action", func(w http.ResponseWriter, r *http.Request) {
        act := actions[rand.Intn(len(actions))]
        json.NewEncoder(w).Encode(map[string]string{"action": act})
    })

    fmt.Println("Action Service running on port 8082")
    http.ListenAndServe(":8082", nil)
}
