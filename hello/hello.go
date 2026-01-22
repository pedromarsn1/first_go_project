package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	intro()

	for {

		showMenu()

		comando := readCommand()

		switch comando {
		case 1:
			fmt.Println("Monitorando...")
			initMonitoring()
		case 2:
			fmt.Println("Exibindo logs...")
		case 0:
			fmt.Println("saindo do programa...")
			os.Exit(0)
		default:
			fmt.Println("Não conheço esse comando")
			os.Exit(-1)
		}
	}

}

func intro() {
	nome := "Pedro"
	versao := 1.1

	fmt.Println("Olá, Sr.", nome)
	fmt.Println("Seu programa está na versão.", versao)
}

func showMenu() {

	fmt.Println("1- Iniciar Monitoramento")
	fmt.Println("2- Exibir Logs")
	fmt.Println("0- Sair do Programa")

}

func readCommand() int {
	var comando int
	fmt.Scan(&comando)

	fmt.Println("Comando escolhido foi", comando)

	return comando
}

func initMonitoring() {

	fmt.Println("MONITORING")

	siteName := "https://www.alura.com.br"

	response, _ := http.Get(siteName) //underline allows us to ignore de return of a variable we wont use when the method returns more than one value

	fmt.Println(response)

	if response.StatusCode == 200 {
		fmt.Println("Site: ", siteName, "funcionando normalmente.")
	} else {
		fmt.Println("Site: ", siteName, " está enfrentando erros. Por favor verificar logs")
		fmt.Println("Status Code: ", response.StatusCode)
	}
}
