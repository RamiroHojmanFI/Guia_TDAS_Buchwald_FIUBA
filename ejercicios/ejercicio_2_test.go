package ejercicios_test

import (
	"math"
	"testing"
	"guia/ejercicios"

	"github.com/stretchr/testify/assert"
)

// Usamos un epsilon pequeño para comparar floats
const epsilon = 0.000001

func TestCrearYAcceder(t *testing.T) {
	c := ejercicios.CrearComplejo(3.0, 4.0)

	// Al ser todo float64, assert.Equal funciona directo con 3.0 y 4.0
	assert.Equal(t, 3.0, c.ParteReal(), "La parte real debe ser 3.0")
	assert.Equal(t, 4.0, c.ParteImaginaria(), "La parte imaginaria debe ser 4.0")
}

func TestSumar(t *testing.T) {
	c1 := ejercicios.CrearComplejo(1.0, 2.0)
	c2 := ejercicios.CrearComplejo(3.0, 4.0)
	
	c1.Sumar(c2) // Modifica c1

	assert.Equal(t, 4.0, c1.ParteReal(), "Suma real falló")
	assert.Equal(t, 6.0, c1.ParteImaginaria(), "Suma imaginaria falló")
}

func TestMultiplicar(t *testing.T) {
	// (1 + 2i) * (3 + 4i) = (3 - 8) + (4 + 6)i = -5 + 10i
	c1 := ejercicios.CrearComplejo(1.0, 2.0)
	c2 := ejercicios.CrearComplejo(3.0, 4.0)
	
	c1.Multiplicar(c2)

	assert.Equal(t, -5.0, c1.ParteReal(), "Multiplicación real falló")
	assert.Equal(t, 10.0, c1.ParteImaginaria(), "Multiplicación imaginaria falló")
}

func TestModulo(t *testing.T) {
	// Módulo de 3 + 4i es 5
	c := ejercicios.CrearComplejo(3.0, 4.0)
	
	// InDelta es fundamental para resultados de funciones como Sqrt o Atan2
	assert.InDelta(t, 5.0, c.Modulo(), epsilon)
}

func TestAngulo(t *testing.T) {
	// Eje imaginario positivo (90 grados)
	c := ejercicios.CrearComplejo(0.0, 1.0)
	esperado := math.Pi / 2
	
	assert.InDelta(t, esperado, c.Angulo(), epsilon)
}