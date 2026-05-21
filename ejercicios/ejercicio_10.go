package ejercicios

type ColaAcotadaIn[T any] interface {
	EstaVacia() bool
	
	VerPrimero() T

	Encolar(T)

	Desencolar() T
}

type nodoColaAcotada[T any] struct {
	dato T
	prox *nodoColaAcotada[T]
}
type colaAcotada[T any] struct {
	primero *nodoColaAcotada[T]
	ultimo  *nodoColaAcotada[T]
	limite int
}

func CrearColaAcotada[T any](k int) ColaAcotadaIn[T]{
	return &colaAcotada[T]{
		primero: nil,
		ultimo: nil,
		limite: k,
	}
}

func CrearNodoAcotado[T any](elem T)  *nodoColaAcotada[T]{
	return &nodoColaAcotada[T]{
		dato: elem,
		prox: nil,
	}
}

func (cola *colaAcotada[T]) EstaVacia() bool{
	return cola.primero == nil
}

func (cola *colaAcotada[T]) VerPrimero() T{
	if cola.EstaVacia(){
		panic("La cola esta vacia")
	}
	return cola.primero.dato
}

func (cola *colaAcotada[T]) Encolar(elem T){
	nodo := CrearNodoAcotado(elem)
	if cola.limite == 0{
		panic("Llegaste al limite de la cola")
	}
	if cola.primero == nil{
		cola.primero = nodo
		cola.ultimo = nodo
		cola.limite--
		return
	}
	
	cola.ultimo.prox=nodo
	cola.ultimo=nodo
	cola.limite--

}

func (cola *colaAcotada[T]) Desencolar() T{
	if cola.EstaVacia() {
		panic("La cola esta vacia")
	}
	aux := cola.primero.dato
	if cola.primero.prox != nil{
	cola.primero = cola.primero.prox
	cola.limite++
	}else{
		cola.primero =nil
		cola.ultimo =nil
		cola.limite++

	}
	return aux
}