package main

import (
	"flag"
	"log"

	"github.com/simples-apps/mock-proxy-service/api"
	"github.com/simples-apps/mock-proxy-service/ui"
)

func main() {
	comInterface := flag.Bool("ui", false, "ativa a interface web")
	flag.Parse()

	servidor := api.NovoServidor()

	if *comInterface {
		ui.RegistrarRotas(servidor)
	} else {
		api.RegistrarRotaRaiz(servidor)
	}

	log.Fatal(servidor.Listen(":3000"))
}
