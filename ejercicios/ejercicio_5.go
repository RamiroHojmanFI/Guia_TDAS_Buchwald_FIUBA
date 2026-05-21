package ejercicios

type nodoLista[T any] struct {
	prox *nodoLista[T]
	dato T
}
type ListaEnlazada[T any] struct {
	prim *nodoLista[T]
}


func (lista *ListaEnlazada[T]) anteKUltimo(k int) T{
	nodoPrimero := lista.prim
	nodoSegundo := lista.prim
	for i:=0;i<k;i++{
		nodoPrimero = nodoPrimero.prox
	}
	for nodoPrimero.prox != nil{
		nodoPrimero = nodoPrimero.prox
		nodoSegundo = nodoSegundo.prox
	}
	return nodoSegundo.dato
}