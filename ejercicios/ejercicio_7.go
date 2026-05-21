package ejercicios

type Cola[T any] interface {

	// EstaVacia devuelve verdadero si la cola no tiene elementos encolados, false en caso contrario.
	EstaVacia() bool

	// VerPrimero obtiene el valor del primero de la cola. Si está vacía, entra en pánico con un mensaje
	// "La cola esta vacia".
	VerPrimero() T

	// Encolar agrega un nuevo elemento a la cola, al final de la misma.
	Encolar(T)

	// Desencolar saca el primer elemento de la cola. Si la cola tiene elementos, se quita el primero de la misma,
	// y se devuelve ese valor. Si está vacía, entra en pánico con un mensaje "La cola esta vacia".
	Desencolar() T

	Multiprimeros(int) []T
}

type nodoCola[T any] struct {
	dato T
	prox *nodoCola[T]
}
type colaEnlazada[T any] struct {
	primero *nodoCola[T]
	ultimo  *nodoCola[T]
}

func CrearColaEnlazada[T any]() Cola[T] {
	return &colaEnlazada[T]{
		primero: nil,
		ultimo:  nil,
	}
}



func (c *colaEnlazada[T]) EstaVacia() bool {
	return c.primero == nil
}

func (c *colaEnlazada[T]) VerPrimero() T {
	if c.EstaVacia() {
		panic("La cola esta vacia")
	}
	return c.primero.dato

}

func crearNodo[T any](elem T) *nodoCola[T] {
	return &nodoCola[T]{
		dato: elem,
		prox: nil,
	}
}

func (c *colaEnlazada[T]) Encolar(elem T) {
	aux := crearNodo(elem)
	if c.primero == nil {
		c.primero = aux
		c.ultimo = aux
		return
	}
	c.ultimo.prox = aux
	c.ultimo = aux

}

func (c *colaEnlazada[T]) Desencolar() T {
	if c.EstaVacia() {
		panic("La cola esta vacia")
	}
	aux := c.primero.dato
	if c.primero.prox != nil {
		c.primero = c.primero.prox
	} else {
		c.primero = nil
		c.ultimo = nil
	}
	return aux
}

func (c *colaEnlazada[T]) Multiprimeros(k int) []T{
	slice:= []T{}
	nodo := c.primero
	contador :=0
	for nodo != nil && contador < k {
		slice =  append(slice, nodo.dato)
		contador +=1
		nodo = nodo.prox
	}
	return slice
}