package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/abdulkaderm36/pokedexcli/internal/pokecache"
)

type config struct {
	Next     *string
	Previous *string
	Val      *string
}

type cliCommand struct {
	name        string
	description string
	callback    func(c *config) error
}

type locationsResult struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type pokemonEncounter struct {
	Pokemon struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"pokemon"`
}

type exploreResult struct {
	ID               int                `json:"id"`
	Name             string             `json:"name"`
	GameIndex        int                `json:"game_index"`
	PokemonEncounter []pokemonEncounter `json:"pokemon_encounters"`
}

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

var cache = pokecache.NewCache(time.Second * 15)

var pokedex map[string]Pokemon = make(map[string]Pokemon)

func cleanInput(text string) []string {
	return strings.Split(strings.Trim(strings.ToLower(text), " "), " ")
}

func commandHelp(c *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	return nil
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func getData(url string) ([]byte, error) {
	cacheBody, ok := cache.Get(url)
	if ok {
		return cacheBody, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	cache.Add(url, body)

	return body, nil
}

func nextLocations(c *config) error {
	body, err := getData(*c.Next)
	if err != nil {
		return err
	}

	var data locationsResult
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	c.Next = &data.Next
	c.Previous = &data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func prevLocations(c *config) error {
	body, err := getData(*c.Previous)
	if err != nil {
		return err
	}

	var data locationsResult
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	c.Next = &data.Next
	c.Previous = &data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func explore(c *config) error {
	if len(strings.Trim(*c.Val, " ")) == 0 {
		return fmt.Errorf("please provide a valid area to explore")
	}
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s", *c.Val)
	body, err := getData(url)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s\n", *c.Val)

	var data exploreResult
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	if len(data.PokemonEncounter) == 0 {
		fmt.Println("No pokemon found at this location")
	}
	for _, pok := range data.PokemonEncounter {
		fmt.Printf("- %s\n", pok.Pokemon.Name)
	}
	return nil
}

func catch(c *config) error {
	if c.Val == nil {
		return fmt.Errorf("no pokemon entered")
	}

	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", *c.Val)
	body, err := getData(url)
	if err != nil {
		return err
	}

	var data Pokemon
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", *c.Val)

	chance := rand.Int()
	if chance < data.BaseExperience {
		fmt.Printf("%s escaped\n", *c.Val)
		return nil
	}

	fmt.Printf("%s was caught!\n", *c.Val)
	fmt.Println("You may now inspect it with the inspect command.")
	pokedex[*c.Val] = data

	return nil
}

func inspect(c *config) error {
	pokemon, ok := pokedex[*c.Val]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %v\n", pokemon.Name)
	fmt.Printf("Height: %v\n", pokemon.Height)
	fmt.Printf("Weight: %v\n", pokemon.Weight)

	fmt.Printf("Stats:\n")
	for _, s := range pokemon.Stats {
		fmt.Printf(" -%v: %v\n", s.Stat.Name, s.BaseStat)
	}

	fmt.Printf("Types:\n")
	for _, s := range pokemon.Types {
		fmt.Printf(" - %v\n", s.Type.Name)
	}

	return nil
}

func pokedexView(c *config) error {
	fmt.Println("Your Pokedex:")
	for k := range pokedex {
		fmt.Printf(" - %s\n", k)
	}

	return nil
}

var commands map[string]cliCommand = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
	"help": {
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
	},
	"map": {
		name:        "map",
		description: "Next locations on the map",
		callback:    nextLocations,
	},
	"mapb": {
		name:        "mapb",
		description: "Previous locations on the map",
		callback:    prevLocations,
	},
	"explore": {
		name:        "explore",
		description: "Get the pokemons for the given area",
		callback:    explore,
	},
	"catch": {
		name:        "catch",
		description: "Catch pokemon",
		callback:    catch,
	},
	"inspect": {
		name:        "inspect",
		description: "Inspect pokemon",
		callback:    inspect,
	},
	"pokedex": {
		name:        "pokedex",
		description: "List pokemon in pokedex",
		callback:    pokedexView,
	},
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	startingURL := "https://pokeapi.co/api/v2/location-area"
	mapConfig := &config{
		Next:     &startingURL,
		Previous: nil,
		Val:      nil,
	}

	fmt.Printf("Pokedex > ")
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), " ")
		if len(line) < 1 {
			fmt.Println("Unknown Command")
			fmt.Printf("Pokedex > ")
			continue
		}

		command, ok := commands[line[0]]
		if !ok {
			fmt.Println("Unknown Command")
			fmt.Printf("Pokedex > ")
			continue
		}

		if len(line) == 2 && len(line[1]) > 0 {
			mapConfig.Val = &line[1]
		}

		if err := command.callback(mapConfig); err != nil {
			log.Fatal(err)
		}

		fmt.Printf("Pokedex > ")
	}
}
