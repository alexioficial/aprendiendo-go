package main

import "fmt"

func main() {
	// 1. Declaración explícita (Declaramos el tipo de dato)
	// Útil cuando declaras una variable pero le asignarás el valor más tarde.
	var nombre string = "Ale"

	// Si no le das un valor inicial, Go le asigna su "Zero Value" (Valor cero).
	// Para los enteros (int) es 0, para los strings es "", para los booleanos es false.
	// ¡No existe el concepto de "undefined" o variables sin inicializar!
	var edad int
	edad = 22 // Le asignamos el valor después

	// 2. Declaración corta con := (Gopher sintaxis)
	// Esta es la forma más común. Go infiere automáticamente que es un string.
	// Te da la velocidad de escritura de Python, pero manteniendo la seguridad de un lenguaje compilado.
	lenguaje := "Go"
	emocionado := true

	// Imprimiendo todo junto. Printf nos permite formatear el texto.
	// %s es para strings, %d para numeros (digitos), %t para booleanos (true/false)
	fmt.Printf("Hola, soy %s, tengo %d años.\n", nombre, edad)
	fmt.Printf("¿Estoy aprendiendo %s? %t\n", lenguaje, emocionado)
}
