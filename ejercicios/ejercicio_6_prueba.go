package ejercicios

import (
)

func Ascendente(pila Pila[int]) bool{ 
	if pila.EstaVacia(){
		panic("La lista esta vacia")
	}
	chequeo := true
	contador :=1
	aux := []int{}
	aux = append(aux, pila.Desapilar())
	for chequeo == true && pila.EstaVacia() == false{
		aux = append(aux, pila.Desapilar())
		if aux[contador] <= aux[contador-1]{
			chequeo = false
		}
		contador+=1
	}
	for i:=len(aux)-1;i>=0;i--{
		pila.Apilar(aux[i])
	}
	return chequeo
}

