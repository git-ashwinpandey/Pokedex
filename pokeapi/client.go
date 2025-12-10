package pokeapi

import (
	"net/http"
	"encoding/json"
	"fmt"
	"io"
	"Pokedex/pokecache"
	"time"
)

type Client struct {
	cache pokecache.Cache
}

func NewClient() Client {
	const cacheInterval = 5 * time.Minute
	return Client{
		cache: pokecache.NewCache(cacheInterval),
	}
}

func (c *Client) ListLocationAreas(pageURL *string) (LocationAreaResponse, error) {
	url := defaultBaseURL + "/location-area/"
	if pageURL != nil {
		url = *pageURL
	}

	// Check cache first
	if data, ok := c.cache.Get(url); ok {
		locationAreaResp := LocationAreaResponse{}
		err := json.Unmarshal(data, &locationAreaResp)
		if err != nil {
			return LocationAreaResponse{}, err
		}
		return locationAreaResp, nil
	}

	// Make HTTP GET request

	res, err := http.Get(url)
	if err != nil {
		return LocationAreaResponse{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 399 {
		return LocationAreaResponse{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	// Store in cache
	c.cache.Add(url, data)

	locationAreaResp := LocationAreaResponse{}
	err = json.Unmarshal(data, &locationAreaResp)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	

	return locationAreaResp, nil
}

// ExploreLocationArea fetches a list of Pokemon in a location area.
func (c *Client) ExploreLocationArea(location string) (LocationAreaDetail, error) {
	url := defaultBaseURL + "/location-area/" + location

	if data, ok := c.cache.Get(url); ok {
		locationAreaDetail := LocationAreaDetail{}
		err := json.Unmarshal(data, &locationAreaDetail)
		if err != nil {
			return LocationAreaDetail{}, err
		}
		return locationAreaDetail, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationAreaDetail{}, err
	}
	defer res.Body.Close()

	if res.StatusCode > 399 {
		return LocationAreaDetail{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaDetail{}, err
	}

	c.cache.Add(url, data)

	locationAreaDetail := LocationAreaDetail{}
	err = json.Unmarshal(data, &locationAreaDetail)
	if err != nil {
		return LocationAreaDetail{}, err
	}

	return locationAreaDetail, nil
}

//
func (c *Client) GetPokemonDetails(pokemonName string) (PokemonInspect, error) {
	url := defaultBaseURL + "/pokemon/" + pokemonName

	if data, ok := c.cache.Get(url); ok {
		pokemonExp := PokemonInspect{}
		err := json.Unmarshal(data, &pokemonExp)
		if err != nil {
			return PokemonInspect{}, err
		}
		return pokemonExp, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return PokemonInspect{}, err
	}
	defer res.Body.Close()
	
	if res.StatusCode > 399 {
		return PokemonInspect{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonInspect{}, err
	}
	
	c.cache.Add(url, data)
	pokemonExp := PokemonInspect{}
	err = json.Unmarshal(data, &pokemonExp)
	if err != nil {
		return PokemonInspect{}, err
	}
	return pokemonExp, nil
}