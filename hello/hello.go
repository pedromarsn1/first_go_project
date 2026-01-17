package main

import (
	"fmt"
)

func main() {
	//	var nome string = "PEU"
	//	var idade int = 33

	//	inferirSemTipo := "sem tipo"
	//	inferirSemTipo2 := 2

	//	fmt.Println("Hello World")
	//	fmt.Println("Olá, ", nome)
	//	fmt.Println("Idade, ", idade)

	//	fmt.Println("Teste inferencia, ", inferirSemTipo)

	//	fmt.Println("Teste inferencia 2, ", inferirSemTipo2)

	//	fmt.Println("Tipo variavem idade é: ", reflect.TypeOf(idade))

	nome := "Pedro"
	versao := 1.1

	fmt.Println("Olá, Sr.", nome)
	fmt.Println("Seu programa está na versão.", versao)

	fmt.Println("1- Iniciar Monitoramento")
	fmt.Println("2- Exibir Logs")
	fmt.Println("0- Sair do Programa")

	var comando int
	fmt.Scan(&comando)

	fmt.Println("Comando escolhido foi", comando)

}
