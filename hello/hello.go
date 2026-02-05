package main

import (
	"bufio"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Constants
const monitoringTimes = 5
const delayTime = 1

func main() {
	intro()

	for {

		registerLog("site-falso", false)
		showMenu()

		comando := readCommand()

		switch comando {
		case 1:
			fmt.Println("Monitorando...")
			initMonitoring()
		case 2:
			fmt.Println("Exibindo logs...")
			printLogs()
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
			registerLog(line, false)
			break
		}

		registerLog(line, true)

	}

	return sites
}

func registerLog(site string, status bool) {
	//O_RDWR permission to read and write on file
	//O_CREATE permission to create a file if it's not created
	//O_APPEND permission to create a line after the other
	arch, err := os.OpenFile("log.txt", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666) //0666 its the default permission from the operation system to create a file

	if err != nil {
		fmt.Println(err)
	}
	//Date formats on go lang needs to be known on doc because its format it is different from other languages
	arch.WriteString(site + " - Online: " + strconv.FormatBool(status) + " - TIME: " + time.Now().Format("02/01/2006  15:04:05") + "\n")

	fmt.Println(arch)
}

func printLogs() {
	arch, err := ioutil.ReadFile("log.txt")

	if err == nil {
		fmt.Println(err)
	}

	fmt.Print(arch)
}
