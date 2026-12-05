package main

import( 

)

func main() {
	startURL := "https://pokeapi.co/api/v2/location-area/"
	config := replConfig{
		commands: getCommands(),
		next:  	  &startURL,
	}
	StartRepl(&config)
}



