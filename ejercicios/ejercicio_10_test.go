package ejercicios_test
import (
	"testing"
	"github.com/stretchr/testify/require"
	TDA "guia/ejercicios"
)

func TestColaAcotadaLimiteCeroAlCrear(t *testing.T) {
	// Si creamos una cola con capacidad 0, no debería permitir encolar nada
	cola := TDA.CrearColaAcotada[int](0)
	
	require.Panics(t, func() {
		cola.Encolar(10)
	})
}

func TestColaAcotadaAlcanzaElLimite(t *testing.T) {
	// Una cola de capacidad 2 debería dejar meter exactamente 2 elementos
	cola := TDA.CrearColaAcotada[string](2)

	require.NotPanics(t, func() {
		cola.Encolar("A")
	})
	require.NotPanics(t, func() {
		cola.Encolar("B")
	})

	// El tercer elemento debería superar el límite y lanzar el pánico esperado
	require.Panics(t, func() {
		cola.Encolar("C")
	})
}

func TestColaAcotadaLiberaEspacioAlDesencolar(t *testing.T) {
	cola := TDA.CrearColaAcotada[int](2)

	cola.Encolar(10)
	cola.Encolar(20)

	// Llenamos la cola y se produce el pánico
	require.Panics(t, func() { cola.Encolar(30) })

	// Al desencolar uno, debería liberarse un lugar en la capacidad de la cola
	require.Equal(t, 10, cola.Desencolar())

	// Ahora debería permitirnos encolar un elemento nuevo sin lanzar pánico
	require.NotPanics(t, func() {
		cola.Encolar(30)
	})

	// Comprobamos el orden de salida restante
	require.Equal(t, 20, cola.Desencolar())
	require.Equal(t, 30, cola.Desencolar())
}

func TestColaAcotadaVaciadoCompletoYReutilizacion(t *testing.T) {
	cola := TDA.CrearColaAcotada[int](1)

	cola.Encolar(100)
	require.Panics(t, func() { cola.Encolar(200) })

	// La vaciamos por completo
	require.Equal(t, 100, cola.Desencolar())
	require.True(t, cola.EstaVacia())

	// Debería permitir volver a usar el espacio que quedó vacío
	require.NotPanics(t, func() {
		cola.Encolar(300)
	})
	require.Equal(t, 300, cola.VerPrimero())
}