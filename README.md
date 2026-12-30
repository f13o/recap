# recap

Encuentra los proyectos en los que trabajaste y recupera el contexto para retomarlos.

```sh
go install ./cmd/recap
recap ~/ws/p
recap -days 2 ~/ws/w
```

Sin argumentos, `recap` revisa el directorio actual y los últimos siete días
calendario, incluido hoy. Muestra hasta cinco registros por proyecto, del más
reciente al más antiguo. Usa `-days 2` para revisar ayer y hoy.

## Elegir dónde buscar

`recap` recorre el directorio indicado y sus subdirectorios. Por ejemplo,
`recap ~/ws/w` incluye seguridad y ambas filiales. Para revisar solo
seguridad, usa `recap ~/ws/w/sec`.

La búsqueda de repositorios se detiene al encontrar una raíz Git. Para incluir
un repositorio anidado, puedes consultarlo directamente.

## Retomar el trabajo

```sh
recap -json ~/ws/w/sec
recap -llm ~/ws/w/sec
```

La vista normal y `-json` son locales. Solo `-llm` envía la evidencia a Codex
CLI para resumir avances, dudas y próximos pasos. Requiere el comando `codex`
autenticado. Usa una sesión efímera con permisos de solo lectura. Revisa el
JSON antes de usar el modelo si los textos pueden contener información sensible.

## Qué incluye

- **Git.** Rama actual, commits de las ramas locales cuyo autor coincide con
  `git config user.email` y rutas de cambios locales según su última modificación.
  Las eliminaciones carecen de esa fecha y se omiten. Los commits compartidos
  se muestran en el repositorio principal cuando también está en el alcance.
- **Jots.** Títulos y casillas de archivos Markdown modificados en `jots/`.
  Se leen directamente del disco. Una casilla puede haber cambiado antes del
  período consultado.

Los avisos se escriben en la salida de errores. Si falla Git en un proyecto,
la consulta continúa con las demás fuentes. El comando no mantiene un índice.

## Desarrollo

Requiere Go 1.22 o posterior y Git.

```sh
mise run go:test
mise run go:build
mise run go:install
```
