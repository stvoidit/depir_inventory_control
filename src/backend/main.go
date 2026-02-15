package main

import (
	"flag"
	"inventory_control/config"
	"inventory_control/server"
	"log"
	"os"
	_ "time/tzdata" // tzdata
)

func init() {
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}

func main() {
	var configFilename string
	flag.StringVar(&configFilename, "config", "/etc/depir_inventory_control/config.json", "--config=config.json")
	flag.Parse()
	cnf, err := config.LoadConfigFromFile(configFilename)
	if err != nil {
		panic(err)
	}
	server.NewApplication(cnf).ListenAndServe()
}
