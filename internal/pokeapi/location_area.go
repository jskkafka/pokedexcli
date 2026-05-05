package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocationArea(name string) (LocationAreaDetail, error) {
	url := baseURL + "/location-area/" + name

	// ⭐ CHECK CACHE FIRST
	if data, ok := c.cache.Get(url); ok {
		var cached LocationAreaDetail
		json.Unmarshal(data, &cached)
		return cached, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaDetail{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaDetail{}, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// ⭐ STORE IN CACHE
	c.cache.Add(url, body)

	var result LocationAreaDetail
	json.Unmarshal(body, &result)

	return result, nil
}
