package docente

import (
	"DocenteEvaluacion/evaluacion"
	"DocenteEvaluacion/interfaces"
	"testing"
)

func TestAgregarYListarEvaluaciones(t *testing.T) {
	doc := NuevoDocente("D-001", "Prof. Alexander")

	ev1 := evaluacion.NuevaEvaluacion("E-01", "D-001")
	ev1.Estado = evaluacion.Finalizada
	ev1.Puntaje = 9.0

	ev2 := evaluacion.NuevaEvaluacion("E-02", "D-001")

	doc.AgregarEvaluacion(*ev1)
	doc.AgregarEvaluacion(*ev2)

	finalizadas := doc.ObtenerEvaluaciones()

	if len(finalizadas) != 1 {
		t.Fatalf("Se esperaba 1 evaluación finalizada, se obtuvieron %d", len(finalizadas))
	}
}

func TestInterfaceEvaluable(t *testing.T) {
	ev := evaluacion.NuevaEvaluacion("E-01", "D-001")
	var _ interfaces.Evaluable = ev
}