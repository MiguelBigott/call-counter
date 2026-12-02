# Call Counter

Aplicación local en Go para registrar llamadas, revisar tendencias y exportar reportes. Creada por Miguel Bigott.

- Registra y corrige el total de llamadas de cualquier día.
- Revisa gráficos diarios y mensuales, promedios y comparaciones.
- Exporta Excel o PDF por fecha, rango o comparación entre meses.
- El modo día o noche se conserva al volver a abrir la aplicación.

## Instalar en Windows

Descarga **CallCounter-Setup** para Windows 10 u 11 de 64 bits en [la última versión](https://github.com/MiguelBigott/call-counter/releases/latest) y sigue el asistente. Instala el programa para tu cuenta, crea un acceso directo en el menú Inicio y ofrece crearlo también en el Escritorio. **Call Counter** se abre en su propia ventana de Windows. Si el equipo necesita Microsoft Edge WebView2, el asistente lo descarga e instala.

La versión instalada guarda sus datos en `%LOCALAPPDATA%\Call Counter`. Si ya tienes `llamadas.json` y `llamadas.json.tema` de la versión anterior, puedes ponerlos junto al instalador antes de abrirlo. El asistente los importa si todavía no existen en la carpeta de datos. La desinstalación conserva esa carpeta.

## Ejecutar desde el código

Necesitas Go 1.27 o posterior para compilar el programa. La interfaz y los iconos se incluyen en el ejecutable. Para desarrollar, puedes usar el servidor local directamente.

```sh
go run . -data ./llamadas.json
```

Abre [http://127.0.0.1:8080](http://127.0.0.1:8080) en tu navegador.

Usa `-data` para indicar otro archivo y `-addr` para cambiar la dirección local. La preferencia del tema se guarda en `llamadas.json.tema` junto al archivo de llamadas.

## Compilar el instalador de Windows

Instala [NSIS 3](https://nsis.sourceforge.io/Download) y ejecuta lo siguiente desde PowerShell. El ejecutable de escritorio y el instalador quedarán en `dist/`.

```powershell
go install github.com/tc-hib/go-winres@v0.3.3
.\installer\build.ps1
```

## Widget para iPhone

[`scriptable/Llamadas.js`](scriptable/Llamadas.js) es un complemento opcional para Scriptable. Lleva su propio registro local y puede importar o exportar datos en JSON.
