package main

import (
	"fmt"
	"os"
)

func main() {

	intro()

	showMenu()

	comando := readCommand()

	//	if comando == 1 {
	//		fmt.Println("Monitorando...")
	//	} else if comando == 2 {
	//		fmt.Println("Exibindo logs...")
	//	} else if comando == 0 {
	//		fmt.Println("saindo do programa...")
	//	} else {
	//		fmt.Println("Não conheço esse comando")
	//	}

	switch comando {
	case 1:
		fmt.Println("Monitorando...")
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

