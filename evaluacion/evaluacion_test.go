package evaluacion

import "testing"

func TestCalcularPromedioInterno(t *testing.T) {
	ev := NuevaEvaluacion("E-101", "D-202")
	ev.Puntaje = 9.5

	esperado := 9.5
	resultado := ev.calcularPromedioInterno()

	if resultado != esperado {
		t.Errorf("Se esperaba %.2f, se obtuvo %.2f", esperado, resultado)
	}
}

func TestAgregarComentario(t *testing.T) {
	ev := NuevaEvaluacion("E-101", "D-202")
	ev.agregarComentario("Buena clase.")

	if len(ev.comentarios) != 1 {
		t.Errorf("El comentario no se guardó")
	}
}