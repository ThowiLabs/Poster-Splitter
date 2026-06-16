# Fecha
2026-06-16

# Objetivo
Corregir el 404 al abrir `http://localhost:<puerto>` cuando el binario se ejecuta desde `dist/` o desde una carpeta diferente a la raíz del proyecto.

# Decisiones tomadas
- Embeber `static/index.html`, `static/css/app.css` y `static/js/app.js` dentro del binario usando `go:embed`.
- Mantener soporte para carpeta externa `-static` si existe `index.html`, útil durante desarrollo.
- Usar la UI embebida como fallback seguro cuando la carpeta externa no existe.

# Arquitectura actual
- `main.go` carga assets con `loadAssets`.
- `internal/server` recibe un `fs.FS` y sirve `/`, `/static/*` y las rutas `/api/*` desde ese sistema de archivos.
- El binario final ya no depende de estar ubicado junto a la carpeta `static/` para mostrar la interfaz.

# Librerías usadas
- Solo librería estándar de Go: `embed`, `io/fs`, `net/http`.

# Archivos importantes modificados
- `main.go`
- `internal/server/handlers.go`
- `main_test.go`
- `README.md`
- `contexto/03-correcion-ui-embebida.md`

# Problemas encontrados
- El servidor anterior usaba `-static static` por defecto.
- Si el usuario ejecutaba el binario desde `dist/`, el programa buscaba `dist/static/index.html`.
- Al no encontrarlo, `/` devolvía `404 page not found`.

# Soluciones implementadas
- Fallback automático a UI embebida.
- Prueba mínima para validar que `loadAssets` devuelve assets embebidos cuando no existe la carpeta externa.
- Prueba mínima de generación de URL pública para `:8080` y `0.0.0.0:8080`.

# Pendientes
- Agregar opción de abrir navegador automáticamente si se desea mejorar comodidad de escritorio.

# Próximos pasos
- Probar el binario desde `dist/` y desde una carpeta temporal sin `static/`.
- Hacer commit inicial después de verificar que `/` responde 200.
