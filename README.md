# Deber 2: Encapsulación e Interfaces con Docente y Evaluación

Este repositorio contiene la solución práctica enfocada en encapsulación estructurada e interfaces dinámicas en Go para la gestión académica de docentes y sus respectivas evaluaciones.

## Lista de Comandos Ejecutados y Resultados

Para validar el correcto funcionamiento del sistema y la arquitectura de pruebas en todos los paquetes, se ejecutó el siguiente comando en la raíz del proyecto:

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

Análisis de Cobertura de Código:
Para auditar detalladamente el porcentaje de cobertura de las pruebas sobre la lógica de negocio, se empleó el comando nativo de Go:

Bash
go test ./... -cover
Resultado Real de Consola:
Plaintext
ok      DocenteEvaluacion/docente       (cached)        coverage: 100.0% of statements
ok      DocenteEvaluacion/evaluacion    2.227s          coverage: 100.0% of statements
?       DocenteEvaluacion/interfaces    [no test files]

Porcentaje de Cobertura Alcanzado
El conjunto de pruebas unitarias e integración diseñado cubre la totalidad de los flujos del sistema:

Módulo docente: 100.0% de sentencias cubiertas.

Módulo evaluacion: 100.0% de sentencias cubiertas tras la incorporación de pruebas para los métodos públicos, privados y estructuras de control condicional.

Módulo interfaces: Reporta [no test files] debido a que este paquete contiene únicamente la declaración de firmas del contrato estructural puro (Evaluable), el cual carece de lógica ejecutable interna y cuya validez se comprueba estáticamente durante el testeo externo de integración.

Archivo de Reflexión Personal
Dificultades: El principal desafío técnico inicial radicó en adaptarme a la mecánica de visibilidad nativa de Go, donde no se emplean palabras clave tradicionales (como public o private), sino que el acceso externo depende estrictamente de escribir la primera letra del identificador en mayúscula o minúscula.

Aprendizajes: Comprendí el valor práctico de las interfaces para desacoplar el diseño de software. Asimismo, asimilé cómo estructurar de forma correcta entornos de pruebas unitarias internas (de caja blanca) para auditar comportamientos encapsulados y pruebas externas para certificar el cumplimiento de contratos de interfaces desde la perspectiva de un cliente del paquete.

Uso de IA: Se utilizó la inteligencia artificial de manera ética como una herramienta de apoyo pedagógico para agilizar el diseño de las aserciones de prueba, guiarme en la estructuración de la arquitectura de paquetes en Go y garantizar la resolución óptima de la cobertura total del código fuente.