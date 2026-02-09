package main

import (
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"runtime"
)

func main() {
	// Sirve los archivos estáticos desde el directorio actual
	fs := http.FileServer(http.Dir("./"))
	http.Handle("/", fs)

	port := ":8080"
	url := "http://localhost" + port

	fmt.Println("Iniciando sistema")
	fmt.Printf("Servidor activo en %s\n", url)

	// Intenta abrir el navegador automáticamente
	openBrowser(url)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal(err)
	}
}

func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = fmt.Errorf("plataforma no soportada")
	}
	if err != nil {
		log.Println("No se pudo abrir el navegador automáticamente:", err)
	}
}
