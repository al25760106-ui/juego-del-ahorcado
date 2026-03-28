package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	palabra := "buho"
	intentos := 6

	progreso := make([]string, len(palabra))
	for i := range progreso {
		progreso[i] = "_"
	}

	usadas := []string{}
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("=== JUEGO DEL AHORCADO ===")

	for intentos > 0 && contiene(progreso, "_") {

		fmt.Println("\nPalabra:", strings.Join(progreso, " "))
		fmt.Println("Intentos restantes:", intentos)
		fmt.Println("Letras usadas:", usadas)
		dibujar(intentos)

		fmt.Print("Ingresa una letra: ")
		input, _ := reader.ReadString('\n')

		input = strings.TrimSpace(input)
		if len(input) == 0 {
			continue
		}

		letra := strings.ToLower(string(input[0]))

		if contiene(usadas, letra) {
			fmt.Println("Ya usaste esa letra")
			continue
		}

		usadas = append(usadas, letra)

		if strings.Contains(palabra, letra) {
			for i := range palabra {
				if string(palabra[i]) == letra {
					progreso[i] = letra
				}
			}
		} else {
			intentos--
			fmt.Println("Incorrecto!")
		}
	}

	if !contiene(progreso, "_") {
		fmt.Println("\nGanaste!")
	} else {
		fmt.Println("\nPerdiste. La palabra era:", palabra)
		dibujar(0)
	}
}

func contiene(lista []string, valor string) bool {
	for _, v := range lista {
		if v == valor {
			return true
		}
	}
	return false
}

func dibujar(intentos int) {
	fmt.Println("\nAhorcado:")

	switch intentos {
	case 5:
		fmt.Println(" O")
	case 4:
		fmt.Println(" O")
		fmt.Println(" |")
	case 3:
		fmt.Println(" O")
		fmt.Println("/|")
	case 2:
		fmt.Println(" O")
		fmt.Println("/|\\")
	case 1:
		fmt.Println(" O")
		fmt.Println("/|\\")
		fmt.Println("/")
	case 0:
		fmt.Println(" O")
		fmt.Println("/|\\")
		fmt.Println("/ \\")
	}
}
