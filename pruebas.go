package main

import (
	tdas "guia/ejercicios"
	"fmt"
)

func verificarResultadoString(actual, esperado []string) {
	if len(actual) != len(esperado) {
		panic(fmt.Sprintf("Fallo de largo: se esperaba %d pero se obtuvo %d", len(esperado), len(actual)))
	}
	for i := range actual {
		if actual[i] != esperado[i] {
			panic(fmt.Sprintf("Fallo en indice %d: se esperaba %s pero se obtuvo %s", i, esperado[i], actual[i]))
		}
	}
}

func verificarResultadoInt(actual, esperado []int) {
	if len(actual) != len(esperado) {
		panic(fmt.Sprintf("Fallo de largo: se esperaba %d pero se obtuvo %d", len(esperado), len(actual)))
	}
	for i := range actual {
		if actual[i] != esperado[i] {
			panic(fmt.Sprintf("Fallo en indice %d: se esperaba %d pero se obtuvo %d", i, esperado[i], actual[i]))
		}
	}
}


func main() {
	//Ejercicio 6
    pila := tdas.CrearPilaDinamica[int]()
	pila.Apilar(40)
	pila.Apilar(30)
	pila.Apilar(20)
	pila.Apilar(10)
	chequeo:=tdas.Ascendente(pila)
	if chequeo{
		fmt.Println("Ordenada")
	}else{
		fmt.Println("desordenada")

	}
	chequeo=tdas.Ascendente(pila)
	if chequeo{
		fmt.Println("Ordenada")
	}else{
		fmt.Println("desordenada")

	}


	// -------------------------------------------------------------
	// Test 1: Filtrar números pares
	// -------------------------------------------------------------
	cola := tdas.CrearColaEnlazada[int]() // Usá tu constructor real
	cola.Encolar(1)
	cola.Encolar(2)
	cola.Encolar(3)
	cola.Encolar(4)
	cola.Encolar(5)

	// Definimos una función que devuelve true solo si el número es par
	esPar := func(n int) bool {
		return n%2 == 0
	}

	fmt.Println("Filtrando cola (dejando solo pares)...")
	tdas.FiltrarCola(cola, esPar)

	// Verificamos los resultados esperando que queden solo el 2 y el 4
	if cola.EstaVacia() {
		fmt.Println("❌ Error: La cola quedó vacía, se esperaba [2, 4]")
		return
	}

	primerElemento := cola.Desencolar()
	if primerElemento != 2 {
		fmt.Printf("❌ Error: Se esperaba el 2 en el frente, pero salió %d\n", primerElemento)
		return
	}

	segundoElemento := cola.Desencolar()
	if segundoElemento != 4 {
		fmt.Printf("❌ Error: Se esperaba el 4 después, pero salió %d\n", segundoElemento)
		return
	}

	if !cola.EstaVacia() {
		fmt.Println("❌ Error: La cola tiene más elementos de los que debería")
		return
	}

	fmt.Println("🎉 ¡Test completado con éxito!")

	fmt.Println("=== CORRIENDO PRUEBAS DE MERGEPILAS ===")

	// -------------------------------------------------------------
	// Test 1: Dos pilas con elementos
	// -------------------------------------------------------------
	fmt.Print("Test 1 (Pilas normales): ")
	p1 := tdas.CrearPilaDinamica[int]() // Reemplazá por tu constructor real
	p2 := tdas.CrearPilaDinamica[int]()

	// Apilamos en p1 (El tope va a ser el 5)
	p1.Apilar(1)
	p1.Apilar(3)
	p1.Apilar(5)

	// Apilamos en p2 (El tope va a ser el 6)
	p2.Apilar(2)
	p2.Apilar(4)
	p2.Apilar(6)

	resultado := tdas.MergePilas(p1, p2)
	
	// Imprimimos lo que devuelve tu función para que puedas chequear el orden
	fmt.Printf("Resultado obtenido: %v\n", resultado)


	// -------------------------------------------------------------
	// Test 2: Una pila vacía y otra con elementos
	// -------------------------------------------------------------
	fmt.Print("Test 2 (Una pila vacía): ")
	p3 := tdas.CrearPilaDinamica[int]()
	p4 := tdas.CrearPilaDinamica[int]()

	p4.Apilar(10)
	p4.Apilar(20)

	resultadoConVacia := tdas.MergePilas(p3, p4)
	fmt.Printf("Resultado obtenido: %v\n", resultadoConVacia)


	// -------------------------------------------------------------
	// Test 3: Ambas pilas vacías
	// -------------------------------------------------------------
	fmt.Print("Test 3 (Ambas vacías):   ")
	p5 := tdas.CrearPilaDinamica[int]()
	p6 := tdas.CrearPilaDinamica[int]()

	resultadoVacias := tdas.MergePilas(p5, p6)
	// Debería mostrar un slice vacío [] o nil
	fmt.Printf("Resultado obtenido: %v\n", resultadoVacias)

	// -------------------------------------------------------------
	// Test 4: Chequeo de efectos colaterales (Estructura de la Pila)
	// -------------------------------------------------------------
	fmt.Println("\n=== CHEQUEO DE ESTADO FINAL ===")
	// Es importante ver si tu función modificó o vació las pilas originales
	if p1.EstaVacia() {
		fmt.Println("💡 Nota: Las pilas originales quedaron vacías después del merge (Comportamiento destructivo normal).")
	} else {
		fmt.Println("💡 Nota: Las pilas originales mantuvieron sus elementos (Hiciste una copia antes de procesar).")
	}
}

