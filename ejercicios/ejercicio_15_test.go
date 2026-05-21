package ejercicios_test

import (
	"testing"
	"github.com/stretchr/testify/require"
	TDAcola "guia/ejercicios"
)

func TestCrearMamushkaVacia(t *testing.T) {
	// Creamos una mamushka de tamaño 5 y color Rojo
	m := TDAcola.CrearMamushka(5, TDAcola.Rojo)

	// Verificamos que se cree con los datos correctos
	require.Equal(t, 5, m.ObtenerTam())
	require.Equal(t, TDAcola.Rojo, m.ObtenerColor())
	
	// Al crearse, no debería tener ninguna otra adentro
	require.Nil(t, m.ObtenerGuardada())
}

func TestGuardarUnaMasChicaExitosamente(t *testing.T) {
	grande := TDAcola.CrearMamushka(10, TDAcola.Azul)
	chica := TDAcola.CrearMamushka(5, TDAcola.Verde)

	// Debería poder guardarla porque 5 < 10
	pudoGuardar := grande.Guardar(chica)
	require.True(t, pudoGuardar)

	// Verificamos que quedó guardada correctamente
	guardada := grande.ObtenerGuardada()
	require.NotNil(t, guardada)
	require.Equal(t, 5, guardada.ObtenerTam())
	require.Equal(t, TDAcola.Verde, guardada.ObtenerColor())
}

func TestNoSePuedeGuardarUnaMayorOIgual(t *testing.T) {
	m1 := TDAcola.CrearMamushka(5, TDAcola.Amarillo)
	m2 := TDAcola.CrearMamushka(5, TDAcola.Rojo)    // Igual tamaño
	m3 := TDAcola.CrearMamushka(8, TDAcola.Naranja) // Mayor tamaño

	// No debería dejar guardar una del mismo tamaño
	require.False(t, m1.Guardar(m2))
	require.Nil(t, m1.ObtenerGuardada())

	// No debería dejar guardar una de mayor tamaño
	require.False(t, m1.Guardar(m3))
	require.Nil(t, m1.ObtenerGuardada())
}

func TestGuardadoRecursivoMultiplesCapas(t *testing.T) {
	grande := TDAcola.CrearMamushka(15, TDAcola.Negro)
	mediana := TDAcola.CrearMamushka(10, TDAcola.Blanco)
	chica := TDAcola.CrearMamushka(5, TDAcola.Marron)

	// Guardamos la mediana dentro de la grande
	require.True(t, grande.Guardar(mediana))

	// Guardamos la chica. Como la grande está ocupada, 
	// tu lógica recursiva debería pasarle la chica a la mediana.
	require.True(t, grande.Guardar(chica))

	// Verificaciones de la estructura interna recursiva:
	// 1. La grande tiene a la mediana
	medianaGuardada := grande.ObtenerGuardada()
	require.NotNil(t, medianaGuardada)
	require.Equal(t, 10, medianaGuardada.ObtenerTam())

	// 2. La mediana tiene a la chica
	chicaGuardada := medianaGuardada.ObtenerGuardada()
	require.NotNil(t, chicaGuardada)
	require.Equal(t, 5, chicaGuardada.ObtenerTam())

	// 3. La chica está vacía
	require.Nil(t, chicaGuardada.ObtenerGuardada())
}

func TestFallaGuardadoRecursivoSiNoEntraEnLaUltima(t *testing.T) {
	grande := TDAcola.CrearMamushka(20, TDAcola.Rojo)
	mediana := TDAcola.CrearMamushka(15, TDAcola.Verde)
	
	// Guardamos mediana en grande (Ok)
	require.True(t, grande.Guardar(mediana))

	// Intentamos guardar una de tamaño 18.
	// Pasa la validación de la grande (18 < 20), pero al delegar a la 
	// mediana, debería fallar porque 18 no es menor que 15.
	intrusa := TDAcola.CrearMamushka(18, TDAcola.Azul)
	
	require.False(t, grande.Guardar(intrusa))

	// Verificamos que la mediana siga teniendo un nil adentro (no se alteró nada)
	require.Nil(t, grande.ObtenerGuardada().ObtenerGuardada())
}