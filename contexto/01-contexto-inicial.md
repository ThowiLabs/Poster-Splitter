# Fecha
2026-06-16

# Objetivo
Reconstruir Poster Splitter desde cero para corregir la precisión del dividido de pósteres y mejorar la interfaz.

# Decisiones tomadas
- Mantener Go como stack principal por binario simple, bajo consumo y despliegue fácil.
- Eliminar dependencias externas para seguir el enfoque Ponytail y evitar librerías abandonadas o innecesarias.
- Generar PDF de forma directa con un escritor PDF mínimo basado en la especificación básica de objetos, páginas, recursos, JPEG embebido y contenido vectorial simple.
- Usar un modelo físico exacto: `columnas × hoja - (columnas - 1) × solapamiento`.

# Arquitectura actual
- `main.go`: arranque HTTP y manejo de señales.
- `internal/server`: rutas, validación, sesiones temporales y respuestas JSON.
- `internal/poster`: tamaños de papel, layout físico, rasterizado bilineal y generación de PDF.
- `static`: interfaz web sin frameworks.

# Librerías usadas
- Solo librería estándar de Go.
- Navegador: HTML, CSS y JavaScript nativo.

# Archivos importantes modificados
- Proyecto reconstruido desde cero.
- `README.md` documenta ejecución, compilación, Docker y uso de impresión.
- `contexto/02-reconstruccion-precision-ui.md` documenta la implementación.

# Problemas encontrados
- El ZIP anterior calculaba el tamaño final del póster como `(hoja - solapamiento) × columnas`, lo que reduce el resultado final y genera imprecisión.
- La dependencia `nfnt/resize` era innecesaria para el nuevo modelo porque se puede muestrear directamente desde la imagen original.
- La UI anterior mezclaba demasiada lógica visual y no explicaba claramente medidas finales, escala y advertencias de impresión.

# Soluciones implementadas
- Nuevo motor de layout con fórmula física correcta.
- Muestreo bilineal por hoja directamente desde la imagen original.
- PDF con guías vectoriales de corte, etiquetas y regla de calibración.
- UI responsive con panel de configuración, preview, resumen de medidas y mensajes claros.

# Pendientes
- Agregar soporte para PDF como entrada si en el futuro se necesita dividir documentos además de imágenes.
- Agregar presets de tamaño final por metros si se quiere que el usuario elija tamaño físico final en vez de filas/columnas.

# Próximos pasos
- Probar impresión real con escala 100%.
- Validar diferentes impresoras con y sin bordes imprimibles.
