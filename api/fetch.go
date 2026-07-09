package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func Fetch(url string, target any) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("fetch failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	err = json.NewDecoder(resp.Body).Decode(target)
	if err != nil {
		return fmt.Errorf("decode failed: %w", err)
	}

	return nil

}
