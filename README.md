# Call Counter

Aplicación local en Go para registrar llamadas, revisar tendencias y exportar reportes. Creada por Miguel Bigott.

- Registra y corrige el total de llamadas de cualquier día.
- Revisa gráficos diarios y mensuales, promedios y comparaciones.
- Exporta Excel o PDF por fecha, rango o comparación entre meses.
- El modo día o noche se conserva al volver a abrir la aplicación.

## Ejecutar

Necesitas Go 1.27 o posterior para compilar el programa. La app usa la biblioteca estándar de Go y lleva el HTML y los iconos dentro del ejecutable.

```sh
go run . -data ./llamadas.json
```

Abre [http://127.0.0.1:8080](http://127.0.0.1:8080) en tu navegador.

Para compilar en Windows:

```powershell
go build -o contador.exe .
.\contador.exe
```

El ejecutable guarda `llamadas.json` junto a él por defecto. La preferencia del tema se guarda en `llamadas.json.tema`. Usa `-data` para indicar otro archivo y `-addr` para cambiar la dirección local. Guarda una copia del archivo de llamadas si vas a mover el programa a otro equipo.

## Widget para iPhone

[`scriptable/Llamadas.js`](scriptable/Llamadas.js) es un complemento opcional para Scriptable. Lleva su propio registro local y puede importar o exportar datos en JSON.
