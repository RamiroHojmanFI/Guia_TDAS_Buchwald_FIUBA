package ejercicios

type Color int

const (
	Rojo Color = iota
	Verde
	Azul
	Amarillo
	Naranja
	Marron
	Negro
	Blanco
)

type Mamushka interface {
	ObtenerColor() Color

	Guardar(Mamushka) bool

	ObtenerTam() int

	ObtenerGuardada() Mamushka
}

type mamushka struct {
	tam      int
	color    Color
	guardada Mamushka
}

func CrearMamushka(tam int, color Color) Mamushka {
	//Aca es un & porque lo crea en memoria
	return &mamushka{
		color:    color,
		tam:      tam,
		guardada: nil,
	}
}

func (m *mamushka) ObtenerColor() Color {
	return m.color
}

func (m *mamushka) Guardar(a_guardar Mamushka) bool {
	if a_guardar.ObtenerTam() >= m.ObtenerTam() {
		return false
	} else if m.guardada == nil {
		m.guardada = a_guardar
		return true
	}
	return m.guardada.Guardar(a_guardar)
}

func (m *mamushka) ObtenerTam() int {
	return m.tam
}

func (m *mamushka) ObtenerGuardada() Mamushka {

	return m.guardada
}
