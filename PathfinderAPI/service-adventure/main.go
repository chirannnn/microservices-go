package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

func fetchData(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("error: %s returned status %d", url, resp.StatusCode)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var data map[string]string
	err = json.Unmarshal(body, &data)
	if err != nil {
		return "", err
	}

	// Return the value of the first key
	for _, v := range data {
		return v, nil
	}

	return "", fmt.Errorf("no data found in response from %s", url)
}

func main() {
	http.HandleFunc("/adventure", func(w http.ResponseWriter, r *http.Request) {
		loc, err := fetchData("http://localhost:8081/location")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		act, err := fetchData("http://localhost:8082/action")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		rew, err := fetchData("http://localhost:8083/reward")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		adventure := fmt.Sprintf("In the %s, you %s and earn %s!", loc, act, rew)
		json.NewEncoder(w).Encode(map[string]string{"adventure": adventure})
	})

	fmt.Println("Adventure Service running on port 8084")
	http.ListenAndServe(":8084", nil)
}
