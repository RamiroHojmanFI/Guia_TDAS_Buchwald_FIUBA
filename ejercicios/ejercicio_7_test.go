package ejercicios_test
import (
	"github.com/stretchr/testify/require"
	"testing"
	TDAcola "guia/ejercicios"
)	
func TestColaMultiprimerosVacia(t *testing.T) {
	// Inicializar la cola (usá tu constructor real)
	cola := TDAcola.CrearColaEnlazada[int]()

	// Si pido elementos a una cola vacía, debe devolver un slice vacío (largo 0)
	resultado := cola.Multiprimeros(5)
	require.Empty(t, resultado)
	require.Equal(t, 0, len(resultado))
}

func TestColaMultiprimerosMenosElementosQueK(t *testing.T) {
	cola := TDAcola.CrearColaEnlazada[int]()
	cola.Encolar(10)
	cola.Encolar(20)

	// Pedimos más elementos de los que hay (k = 5, pero hay 2)
	resultado := cola.Multiprimeros(5)

	// Debe devolver un slice con los elementos que había, en el orden correcto
	require.Equal(t, 2, len(resultado))
	require.Equal(t, []int{10, 20}, resultado)

	// CRUCIAL: Verificar que la cola NO se haya modificado (es una consulta)
	require.False(t, cola.EstaVacia())
	require.Equal(t, 10, cola.VerPrimero())
}

func TestColaMultiprimerosElementosExactosYMas(t *testing.T) {
	cola := TDAcola.CrearColaEnlazada[string]()
	cola.Encolar("A")
	cola.Encolar("B")
	cola.Encolar("C")
	cola.Encolar("D")

	// Caso A: Pedimos exactamente K elementos menores al total
	resultadoParcial := cola.Multiprimeros(2)
	require.Equal(t, []string{"A", "B"}, resultadoParcial)

	// Caso B: Pedimos exactamente la misma cantidad de elementos que tiene la cola
	resultadoTotal := cola.Multiprimeros(4)
	require.Equal(t, []string{"A", "B", "C", "D"}, resultadoTotal)
	
	// La cola original debe seguir intacta
	require.Equal(t, "A", cola.VerPrimero())
}

func TestColaMultiprimerosConKZero(t *testing.T) {
	cola := TDAcola.CrearColaEnlazada[int]()
	cola.Encolar(1)
	cola.Encolar(2)

	// Si pido 0 elementos, debería devolver un slice vacío
	resultado := cola.Multiprimeros(0)
	require.Empty(t, resultado)
}