package ejercicios

func MergePilas(pila1, pila2 Pila[int]) []int{
	numeros_ordenados:= []int{}
	for !pila1.EstaVacia() && !pila2.EstaVacia(){
		if pila1.VerTope() < pila2.VerTope(){
			numeros_ordenados = append(numeros_ordenados, pila2.Desapilar())
		}else if pila1.VerTope() > pila2.VerTope(){
			numeros_ordenados = append(numeros_ordenados, pila1.Desapilar())
		}else{
			numeros_ordenados = append(numeros_ordenados, pila1.Desapilar())

		}
	}
	for !pila1.EstaVacia(){
		numeros_ordenados = append(numeros_ordenados, pila1.Desapilar())
	}
	for !pila2.EstaVacia(){
		numeros_ordenados = append(numeros_ordenados, pila2.Desapilar())
	}
	for i:=0; i< len(numeros_ordenados)/2;i++{
		numeros_ordenados[i],numeros_ordenados[len(numeros_ordenados)-1-i] = numeros_ordenados[len(numeros_ordenados)-1-i],numeros_ordenados[i] 
	}
	return numeros_ordenados
}