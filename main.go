package main

import (
	"flag"
	"log"

	"github.com/simples-apps/mock-proxy-service/api"
	"github.com/simples-apps/mock-proxy-service/ui"
)

func main() {
	comUI := flag.Bool("ui", false, "ativa a interface web")
	flag.Parse()

	servidor := api.NovoServidor()

	if *comUI {
		ui.RegistrarRotas(servidor)
	}

	log.Fatal(servidor.Listen(":3000"))
}
