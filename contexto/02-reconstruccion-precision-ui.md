# Fecha
2026-06-16

# Objetivo
Implementar una versión limpia de Poster Splitter con mayor precisión geométrica y una UI más clara.

# Decisiones tomadas
- La precisión se basa en coordenadas globales del póster ensamblado, no en recortes variables por borde.
- Cada hoja representa un rectángulo completo de tamaño físico `pageW × pageH`.
- El origen de cada hoja avanza `pageSize - overlap`.
- El área final ensamblada queda en `step × (n - 1) + pageSize`.
- Las zonas de solapamiento se duplican de forma natural porque dos páginas vecinas muestrean las mismas coordenadas globales.

# Arquitectura actual
- `internal/poster/layout.go` calcula medidas en mm y px.
- `internal/poster/raster.go` crea cada tile con muestreo bilineal.
- `internal/poster/pdf.go` escribe el PDF.
- `internal/server/handlers.go` expone `/api/upload`, `/api/generate` y `/api/preview`.

# Librerías usadas
- Go standard library: `net/http`, `image`, `image/jpeg`, `image/png`, `crypto/rand`, `context`, `os/signal`.
- Sin dependencias externas.

# Archivos importantes modificados
- `internal/poster/config.go`
- `internal/poster/layout.go`
- `internal/poster/raster.go`
- `internal/poster/pdf.go`
- `internal/server/session.go`
- `internal/server/handlers.go`
- `static/index.html`
- `static/css/app.css`
- `static/js/app.js`

# Problemas encontrados
- El sistema anterior achicaba el póster por un solapamiento completo en cada eje.
- El preview no estaba obligado a coincidir exactamente con el backend si cambiaban fórmulas.
- El PDF dependía de librerías externas para tareas que podían resolverse con código directo y limitado.

# Soluciones implementadas
- Un único modelo de layout compartido conceptualmente por backend y frontend.
- Tests unitarios para fórmula final, orientación y límites.
- Validación centralizada de configuración.
- UI que muestra tamaño final real, páginas totales, DPI y recomendaciones de impresión.

# Pendientes
- Añadir prueba visual automática comparando overlap izquierdo/derecho con una imagen sintética.
- Soporte para entrada HEIC/WebP si se decide aceptar dependencias o conversión previa.

# Próximos pasos
- Crear workflow de releases si el repo se va a publicar.
- Agregar binarios multiplataforma automatizados.
