# recap

Encuentra los proyectos en los que trabajaste y recupera el contexto para retomarlos.

```sh
go install ./cmd/recap
recap ~/ws/p
recap -days 2 ~/ws/w
```

Sin argumentos, `recap` revisa el directorio actual y los últimos siete días
calendario, incluido hoy. Muestra los cinco archivos con actividad más reciente
de cada proyecto. Cada ruta aparece una sola vez, con la fecha y el detalle
de su última actividad. Usa `-days 2` para revisar ayer y hoy.

## Elegir dónde buscar

`recap` recorre el directorio indicado y sus subdirectorios. Por ejemplo,
`recap ~/ws/w` incluye seguridad y ambas filiales. Para revisar solo
seguridad, usa `recap ~/ws/w/sec`.

La búsqueda de repositorios se detiene al encontrar una raíz Git. Para incluir
un repositorio anidado, puedes consultarlo directamente.

## Correos de autor

Al ejecutar `recap` en una terminal, el comando propone los correos configurados
en los repositorios consultados. También busca correos en los commits del
período cuyo nombre de autor coincide con un nombre configurado en Git o
asociado a un correo conocido.

- `y` guarda el correo para todos los proyectos y lo usa en la consulta actual.
- `n` descarta la sugerencia y evita que vuelva a aparecer. El correo de Git
  sigue contando en el repositorio donde está configurado.
- Enter deja la decisión para la próxima consulta.

Con `--json` o la salida redirigida, el comando no pregunta ni guarda correos.

Usa `author add` para registrar otro correo desde cualquier directorio y
`author list` para ver los correos registrados en `recap`.

```sh
recap author add anterior@example.org
recap author list
```

`recap` suma esos correos al `user.email` de cada repositorio sin cambiar la
configuración de Git. Los guarda en `~/.config/recap/authors`, uno por línea.
Los descartados quedan en `ignored-authors` en el mismo directorio.
Si definiste `XDG_CONFIG_HOME`, usa `$XDG_CONFIG_HOME/recap/`.

## Ver todos los archivos

Usa `--json` para obtener todos los archivos con actividad en el período.
El campo `ref` contiene la ruta completa relativa al proyecto, incluso cuando
la tabla abrevia las carpetas intermedias.

```sh
recap --json ~/ws/w/sec
```

## Qué incluye

- **local** muestra archivos con cambios pendientes, incluidos los nuevos
  que Git no ignora. Usa la fecha de modificación en disco y el estado de Git.
- **commit** muestra los archivos de commits en ramas locales cuyo correo de
  autor coincide con `git config user.email` o con alguno de los correos
  registrados en `recap`. Usa la fecha y el asunto del
  commit. Si el repositorio principal está en el alcance, allí se muestran
  los commits compartidos con sus worktrees.
- **jot** muestra títulos y casillas de archivos Markdown modificados en `jots/`.
  Se leen directamente del disco. Una casilla puede haber cambiado antes del
  período consultado.

Solo aparecen rutas que existen en el directorio del proyecto. Las fechas de
modificación en disco por sí solas no identifican quién editó el archivo.

Los avisos se escriben en la salida de errores. Si falla Git en un proyecto,
la consulta continúa con las demás fuentes. El comando no mantiene un índice.

## Desarrollo

Requiere Go 1.22 o posterior y Git.

```sh
mise run go:test
mise run go:build
mise run go:install
```
