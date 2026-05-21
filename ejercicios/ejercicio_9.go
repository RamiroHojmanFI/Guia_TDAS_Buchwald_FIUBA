package ejercicios

type Lista[T any] interface {
	EstaVacia() bool
	InsertarPrimero(T)
	InsertarUltimo(T)
	BorrarPrimero() T
	VerPrimero() T
	VerUltimo() T
	Largo() int
}
const (
	_errorListaVacia        = "La lista esta vacia"
	_errorIteradorTerminado = "El iterador termino de iterar"
)

type listaEnlazada[T any] struct {
	primero *nodo[T]
	ultimo  *nodo[T]
	largo   int
}

type nodo[T any] struct {
	dato      T
	siguiente *nodo[T]
}


func CrearListaEnlazada[T any]() *listaEnlazada[T] {
	return &listaEnlazada[T]{
		primero: nil,
		ultimo:  nil,
		largo:   0,
	}
}

func crearNodoLista[T any](elem T) *nodo[T] {
	nuevoNodo := nodo[T]{
		dato:      elem,
		siguiente: nil,
	}
	return &nuevoNodo
}

func (lista listaEnlazada[T]) EstaVacia() bool {
	return lista.primero == nil
}

func (lista *listaEnlazada[T]) InsertarPrimero(elem T) {
	nuevoNodo := crearNodoLista(elem)
	if lista.EstaVacia() {
		lista.ultimo = nuevoNodo
	} else {
		nuevoNodo.siguiente = lista.primero
	}
	lista.primero = nuevoNodo
	lista.largo++
}

func (lista *listaEnlazada[T]) BorrarPrimero() T {
	if lista.EstaVacia() {
		panic(_errorListaVacia)
	}
	aux := lista.primero.dato

	lista.primero = lista.primero.siguiente
	if lista.primero == nil {
		lista.ultimo = nil
	}
	lista.largo--
	return aux
}

func (lista *listaEnlazada[T]) VerPrimero() T {
	if lista.EstaVacia() {
		panic(_errorListaVacia)
	}
	return lista.primero.dato
}

func (lista *listaEnlazada[T]) Largo() int {
	return lista.largo
}

func (lista listaEnlazada[T]) VerUltimo() T {
	if lista.EstaVacia() {
		panic(_errorListaVacia)
	}
	return lista.ultimo.dato
}

func (lista *listaEnlazada[T]) InsertarUltimo(elem T) {
	nodoNuevo := crearNodoLista(elem)
	if lista.EstaVacia() {
		lista.primero = nodoNuevo
	} else {
		lista.ultimo.siguiente = nodoNuevo
	}
	lista.ultimo = nodoNuevo
	lista.largo++
}

func (lista *listaEnlazada[T]) Invertir(){
	actual := lista.primero
	anterior := (*nodo[T])(nil)
	lista.primero, lista.ultimo = lista.ultimo, lista.primero
	for actual != nil{
		siguiente := actual.siguiente
		actual.siguiente = anterior
		anterior = actual
		actual = siguiente
	}
}

