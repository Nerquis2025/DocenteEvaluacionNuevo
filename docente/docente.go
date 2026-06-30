package docente

import "DocenteEvaluacion/evaluacion"

type Docente struct {
	ID           string
	Nombre       string
	evaluaciones []evaluacion.Evaluacion
}

func NuevoDocente(id, nombre string) *Docente {
	return &Docente{
		ID:           id,
		Nombre:       nombre,
		evaluaciones: []evaluacion.Evaluacion{},
	}
}

func (d *Docente) validarEvaluacion(eval evaluacion.Evaluacion) bool {
	return eval.DocenteID == d.ID
}

func (d *Docente) AgregarEvaluacion(eval evaluacion.Evaluacion) {
	if d.validarEvaluacion(eval) {
		d.evaluaciones = append(d.evaluaciones, eval)
	}
}

func (d *Docente) ObtenerEvaluaciones() []evaluacion.Evaluacion {
	var finalizadas []evaluacion.Evaluacion
	for _, eval := range d.evaluaciones {
		if eval.EstaFinalizado() {
			finalizadas = append(finalizadas, eval)
		}
	}
	return finalizadas
}