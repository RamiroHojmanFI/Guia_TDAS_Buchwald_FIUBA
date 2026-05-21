package ejercicios

import "math"

type Complejo interface {
	Multiplicar(otro *NumeroComplejo)
	Sumar(otro *NumeroComplejo)
	ParteReal() float64
	ParteImaginaria() float64
	Modulo() float64
	Angulo() float64
}

type NumeroComplejo struct {
	real float64
	img  float64
}

// CrearComplejo devuelve un puntero a NumeroComplejo, que implementa la interfaz
func CrearComplejo(r float64, i float64) *NumeroComplejo {
	return &NumeroComplejo{
		real: r,
		img:  i,
	}
}

func (complejo *NumeroComplejo) Multiplicar(operador *NumeroComplejo) {
	auxReal := complejo.real
	complejo.real = (complejo.real * operador.real) - (complejo.img * operador.img)
	complejo.img = (complejo.img * operador.real) + (auxReal * operador.img)
}

func (complejo *NumeroComplejo) Sumar(operador *NumeroComplejo) {
	complejo.real += operador.real
	complejo.img += operador.img
}

func (complejo *NumeroComplejo) ParteReal() float64 {
	return complejo.real
}

func (complejo *NumeroComplejo) ParteImaginaria() float64 {
	return complejo.img
}

func (complejo *NumeroComplejo) Modulo() float64 {
	// Ya no hace falta el cast a float64() porque ya son de ese tipo
	return math.Sqrt(complejo.real*complejo.real + complejo.img*complejo.img)
}

func (complejo *NumeroComplejo) Angulo() float64 {
	return math.Atan2(complejo.img, complejo.real)
}