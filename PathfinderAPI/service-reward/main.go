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

    rewards := []string{
        "100 gold coins",
        "Magic sword",
        "Friendship of a wizard",
        "Ancient spellbook",
        "Rare gem",
    }

    http.HandleFunc("/reward", func(w http.ResponseWriter, r *http.Request) {
        rew := rewards[rand.Intn(len(rewards))]
        json.NewEncoder(w).Encode(map[string]string{"reward": rew})
    })

    fmt.Println("Reward Service running on port 8083")
    http.ListenAndServe(":8083", nil)
}
