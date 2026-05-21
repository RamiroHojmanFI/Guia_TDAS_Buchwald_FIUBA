package ejercicios_test

import (
	TDAlista "guia/ejercicios"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestListaInvertirVacia(t *testing.T) {
	lista := TDAlista.CrearListaEnlazada[int]()

	// Invertir una lista vacía no debería tirar panic ni romper nada
	require.NotPanics(t, func() { lista.Invertir() })
	
	// Debería seguir vacía y con largo 0
	require.True(t, lista.EstaVacia())
	require.Equal(t, 0, lista.Largo())
}

func TestListaInvertirUnSoloElemento(t *testing.T) {
	lista := TDAlista.CrearListaEnlazada[string]()
	lista.InsertarPrimero("A")

	lista.Invertir()

	// Una lista de un elemento invertida queda exactamente igual
	require.Equal(t, 1, lista.Largo())
	require.Equal(t, "A", lista.VerPrimero())
	require.Equal(t, "A", lista.VerUltimo())
}

func TestListaInvertirVariosElementos(t *testing.T) {
	lista := TDAlista.CrearListaEnlazada[int]()
	lista.InsertarUltimo(10)
	lista.InsertarUltimo(20)
	lista.InsertarUltimo(30)
	lista.InsertarUltimo(40)

	// El orden original es: 10 -> 20 -> 30 -> 40
	require.Equal(t, 10, lista.VerPrimero())
	require.Equal(t, 40, lista.VerUltimo())

	lista.Invertir()

	// Ahora el orden debería ser: 40 -> 30 -> 20 -> 10
	require.Equal(t, 4, lista.Largo())
	
	// El nuevo primero tiene que ser el viejo último
	require.Equal(t, 40, lista.VerPrimero())
	
	// El nuevo último tiene que ser el viejo primero
	require.Equal(t, 10, lista.VerUltimo())

	// Si vamos borrando desde el principio, tienen que salir en el nuevo orden
	require.Equal(t, 40, lista.BorrarPrimero())
	require.Equal(t, 30, lista.BorrarPrimero())
	require.Equal(t, 20, lista.BorrarPrimero())
	require.Equal(t, 10, lista.BorrarPrimero())
	
	require.True(t, lista.EstaVacia())
}

func TestListaInvertirDosVecesVuelveAlOriginal(t *testing.T) {
	lista := TDAlista.CrearListaEnlazada[int]()
	lista.InsertarUltimo(1)
	lista.InsertarUltimo(2)
	lista.InsertarUltimo(3)

	// Invertimos una vez (3 -> 2 -> 1)
	lista.Invertir()
	require.Equal(t, 3, lista.VerPrimero())

	// Invertimos de nuevo (Vuelve a: 1 -> 2 -> 3)
	lista.Invertir()
	require.Equal(t, 1, lista.VerPrimero())
	require.Equal(t, 3, lista.VerUltimo())
}