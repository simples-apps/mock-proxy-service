package main

import (
	"context"
	"flag"
	"log"

	"github.com/simples-apps/mock-proxy-service/api"
	"github.com/simples-apps/mock-proxy-service/infraestrutura"
	"github.com/simples-apps/mock-proxy-service/ui"
)

func main() {
	comInterface := flag.Bool("ui", false, "ativa a interface web")
	flag.Parse()

	cliente, err := infraestrutura.NovoCliente(context.Background())
	if err != nil {
		log.Fatalf("erro ao inicializar banco de dados: %v", err)
	}
	defer cliente.Close()

	servidor := api.NovoServidor()

	if *comInterface {
		ui.RegistrarRotasComCliente(servidor, cliente)
	} else {
		api.RegistrarRotaRaiz(servidor)
	}

	api.RegistrarRotas(servidor, cliente)

	log.Fatal(servidor.Listen(":3000"))
}
