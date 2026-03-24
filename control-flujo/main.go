package main

import "fmt"

func main() {
	edad := 22
	if edad >= 18 {
		fmt.Println("Eres mayior, puedes pasar")
	} else {
		fmt.Println("Ño eres mayior, no puedes pasar")
	}

	// Go permite declarar una variable DENTRO del mismo 'if'.
	// Es súper útil para manejar errores o variables temporales que solo vivirán en esta comprobación.
	if limite := 100; edad < limite {
		fmt.Println("Aún no llegas al límite de", limite)
	}

	// Si intentas imprimir 'limite' aquí afuera, Go te dará un error porque ya no existe.

	// --- 2. EL BUCLE FOR ---

	// A. El "For" clásico (inicializacion; condicion; incremento)
	fmt.Println("\n--- For Clásico ---")
	for i := 1; i <= 3; i++ {
		fmt.Printf("Iteración número: %d\n", i)
	}

	// B. El "For" actuando como "While" (solo le pasas la condicion)
	fmt.Println("\n--- For estilo While ---")
	contador := 1
	for contador <= 3 {
		fmt.Println("Contador en:", contador)
		contador++
	}

	// C. El "For" infinito
	// Se usa mucho en servidores backend o al escuchar eventos del sistema operativo
	/*
		for {
			fmt.Println("Ejecutando para siempre...")
		}
	*/

	estadosPedido := []string{"Pendiente", "En el restaurante", "En camino", "Entregado"}

	// 1. Con indice y valor (equivalente a enumerate() en Python)
	fmt.Println("--- Iteración completa ---")
	for indice, estado := range estadosPedido {
		fmt.Printf("Paso %d: %s\n", indice, estado)
	}

	// Como Go es estricto y no te deja tener variables declaradas sin usar,
	// utilizamos el guion bajo (_) que es el "Blank Identifier" para ignorar el índice.
	fmt.Println("\n--- Solo los valores ---")
	for _, estado := range estadosPedido {
		fmt.Printf("Estado actual: %s\n", estado)
	}
}
