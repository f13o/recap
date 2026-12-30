# ¿Qué debería ayudarme a recordar recap?

Discusión del 30 de diciembre de 2026. El alcance del producto sigue abierto.

**Criterio de éxito acordado.** Poder abrir la terminal un lunes, ejecutar
`recap` y recuperar el contexto de trabajo en menos de un minuto.

En un día puedo trabajar en varios repositorios. Al día siguiente, o una semana
después, a veces olvido en cuáles estuve y dónde quedé. Si para recuperar el
contexto tengo que recordar primero qué repositorio abrir, ya tengo parte del
problema encima.

## Qué aprendimos de la prueba

Probamos una vista consolidada de pendientes en una nota. Quedó una pregunta
más útil para explorar. ¿Cuánto contexto se puede reconstruir bajo demanda a
partir de las huellas que ya deja el trabajo?

La [prueba de concepto](../README.md) separa la recolección repetible de
evidencia de la síntesis con un modelo. El comando reúne actividad de Git
y Jots en el directorio indicado y sus subdirectorios.

En la prueba inicial, que incluía conversaciones de Codex, `recap -json` mostró
14 registros de dos proyectos en siete días en el espacio de seguridad.
Para reconstruir el próximo paso y recuperar los plazos hubo que abrir las
notas referenciadas. El caso sirve para evaluar cuánto trabajo de interpretación
sigue recayendo en quien lee el resumen.

## Actividad y continuidad

La actividad responde «¿qué hice?». La continuidad responde «¿dónde quedé y
qué necesito para seguir?». Un ejemplo de cómo podría leerse el mismo trabajo
a dos niveles de detalle.

**Actividad.** El martes modifiqué cuatro documentos, preparé un inventario de
proveedores y dejé una tarea sobre la política de seguridad. El miércoles
investigué los sistemas de transmisión de archivos.

**Punto de partida para retomar.** Antes de redactar la política para el
Directorio, quedé en la pregunta 3 de la entrevista. Abrir el inventario de
proveedores e identificar cuáles son indispensables desde el primer día de
operación. Registrar la respuesta antes de avanzar. La entrega deseada es el
7 de enero y el plazo vence el 15 de enero de 2027.

La investigación del miércoles fue la actividad más reciente. La evidencia
disponible no permite saber si cambió alguna decisión sobre la política.
¿Cómo debería aparecer esa incertidumbre en el resumen?

## Qué merece espacio

El volumen de actividad puede ser engañoso. Una conversación de cinco minutos
puede contener una decisión que condicione semanas de trabajo. Estos ejemplos
ilustran posibles criterios de relevancia que todavía hay que evaluar.

- Una revisión de permisos que condiciona la aprobación de un cambio merece
  atención aunque solo haya dejado una nota.
- Tres commits que aclaran el proceso de incorporación podrían resumirse en
  una línea si el trabajo terminó. Un problema de acceso que sigue bloqueando
  ese proceso podría merecer más espacio.
- Traducir instrucciones o crear y eliminar un README aporta poco al momento
  de retomar el trabajo, salvo que se haya tomado una decisión que siga vigente.

## Preguntas para definir el producto

Una primera forma de evaluar el resumen sería intentar responder, en menos de
un minuto, estas cuatro preguntas.

1. ¿Qué proyectos tengo en curso?
2. ¿Dónde quedé en cada uno?
3. ¿Qué necesito resolver para avanzar?
4. ¿Hay algún compromiso o plazo que deba recordar?

Queda por decidir si basta con reconstruir la actividad reciente o si interesa
mantener el estado de proyectos que llevan tiempo sin actividad. Por ejemplo,
¿debería reaparecer el lunes un compromiso que vence el viernes si su última
mención quedó fuera de la ventana de búsqueda?

También queda por explorar cuándo conviene ampliar los extractos de Jots,
cómo incorporar las conversaciones de Codex, qué fuentes abrir para respaldar
la síntesis y cómo distinguir un próximo paso acordado de una sugerencia del
modelo. Recuperar el historial de repositorios que cambiaron de ubicación
tiene baja prioridad por ahora.
