package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)


//GetPokemon
func (c *Client) GetPokemon(name string) (Pokemon, error) {
	url := baseURL + "/pokemon/" + name

	//  cache check
	if data, ok := c.cache.Get(url); ok {
		var cached Pokemon
		json.Unmarshal(data, &cached)
		return cached, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Pokemon{}, err
	}

	// store in cache
	c.cache.Add(url, body)

	var result Pokemon
	json.Unmarshal(body, &result)

	return result, nil
}
