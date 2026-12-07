package main

import (
	"fmt"

	"github.com/eduardosm123/go-api-rest.git/models"
	"github.com/eduardosm123/go-api-rest.git/routes"
)

func main() {
	models.Personalidades = []models.Personalidade{
		{Id: 1, Nome: "Nome 1", Historia: "historia 1"},
		{Id: 2, Nome: "Nome 2", Historia: "historia 2"},
	}

	fmt.Println("Servidor iniciado")
	routes.HandleRequest()
}
