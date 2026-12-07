package routes

import (
	"log"
	"net/http"

	"github.com/eduardosm123/go-api-rest.git/controller"
)

func HandleRequest() {
	http.HandleFunc("/", controller.Home)
	log.Fatal(http.ListenAndServe(":8000", nil))
}
