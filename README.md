# Deber 2: Encapsulación e Interfaces con Docente y Evaluación

Este repositorio contiene la solución práctica enfocada en encapsulación estructurada e interfaces dinámicas en Go para la gestión académica de docentes y sus respectivas evaluaciones.

## Comandos Ejecutados y Resultados
Para validar el correcto funcionamiento del sistema y la arquitectura de pruebas, se ejecutó el comando en la raíz del proyecto:

```bash
go test ./... -v
C:\Users\nerqu\DocenteEvaluacionNuevo>go test ./... -v
=== RUN   TestAgregarYListarEvaluaciones
--- PASS: TestAgregarYListarEvaluaciones (0.00s)
=== RUN   TestInterfaceEvaluable
--- PASS: TestInterfaceEvaluable (0.00s)
PASS
ok      DocenteEvaluacion/docente       1.668s
=== RUN   TestCalcularPromedioInterno
--- PASS: TestCalcularPromedioInterno (0.00s)
=== RUN   TestAgregarComentario
--- PASS: TestAgregarComentario (0.00s)
PASS
ok      DocenteEvaluacion/evaluacion    1.677s
?       DocenteEvaluacion/interfaces    [no test files]