package ejercicios

func FiltrarCola[K any](cola Cola[K], filtro func(K) bool) {
	aux := CrearColaEnlazada[K]()
	for !cola.EstaVacia() {
		if filtro(cola.VerPrimero()) {
			aux.Encolar(cola.VerPrimero())
		}
		cola.Desencolar()
	}
	for !aux.EstaVacia() {
		cola.Encolar(aux.Desencolar())
	}
}
