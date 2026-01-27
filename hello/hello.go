package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Constants
const monitoringTimes = 5
const delayTime = 10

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

	//Arrays
	//	var arr [4]string
	//	arr[0] = "https://www.alura.com.br"
	//	arr[1] = "www.airbnb.com.br"
	//	fmt.Println(arr)

	//Slices

	siteNames := readArchieveSites()

	for i := 0; i < monitoringTimes; i++ {

		for i, siteName := range siteNames { //for each
			fmt.Println("Estou passando na posição", i, "do meu slice e essa posição tem o site: ", siteName)

			getSiteHealth(siteName)
		}

		time.Sleep(delayTime * time.Minute) //it waits by 5 minutes to start again

	}

}

func getSiteHealth(siteName string) {

	response, err := http.Get(siteName) //underline allows us to ignore de return of a variable we wont use when the method returns more than one value

	if err != nil {
		fmt.Println("An Error Ocurred while reaching for site", err)
	}

	fmt.Println(response)

	if response.StatusCode == 200 {
		fmt.Println("Site: ", siteName, "funcionando normalmente.")
	} else {
		fmt.Println("Site: ", siteName, " está enfrentando erros. Por favor verificar logs")
		fmt.Println("Status Code: ", response.StatusCode)
	}
}

func readArchieveSites() []string {

	var sites []string

	archieve, err := os.Open("sites.txt") //reads archieve

	if err != nil { // check if error is null
		fmt.Println("An Error Ocurred", err)
	}

	fmt.Println(archieve)

	reader := bufio.NewReader(archieve) //gets the archieve

	for {
		line, err := reader.ReadString('\n') // reads util the break of line

		line = strings.TrimSpace(line)

		fmt.Println(line)

		sites = append(sites, line)

		if err == io.EOF { //stops when the file gives back the error end of file
			break
		}
	}

	return sites
}
