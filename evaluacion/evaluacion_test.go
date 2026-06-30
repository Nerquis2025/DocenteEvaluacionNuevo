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

// --- NUEVOS TESTS PARA SUBIR COBERTURA AL 100% ---

func TestCalcularPromedioPublico(t *testing.T) {
	ev := NuevaEvaluacion("E-101", "D-202")
	ev.Puntaje = 8.5

	resultado := ev.CalcularPromedio()
	if resultado != 8.5 {
		t.Errorf("Se esperaba 8.5, se obtuvo %.2f", resultado)
	}
}

func TestAgregarComentarioPublico(t *testing.T) {
	ev := NuevaEvaluacion("E-101", "D-202")
	
	// Caso 1: Comentario válido
	ev.AgregarComentarioPublico("Excelente metodología")
	if len(ev.comentarios) != 1 {
		t.Errorf("Se esperaba 1 comentario, se tienen %d", len(ev.comentarios))
	}

	// Caso 2: Comentario vacío (debe ignorarse para cubrir la condición del IF)
	ev.AgregarComentarioPublico("")
	if len(ev.comentarios) != 1 {
		t.Errorf("El comentario vacío no debió agregarse")
	}
}

func TestGetEstadoYEstaFinalizado(t *testing.T) {
	ev := NuevaEvaluacion("E-101", "D-202")
	
	if ev.GetEstado() != "borrador" {
		t.Errorf("Estado inicial incorrecto")
	}

	if ev.EstaFinalizado() {
		t.Errorf("No debería estar finalizado en estado borrador")
	}
}