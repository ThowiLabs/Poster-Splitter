# Poster Splitter

Poster Splitter divide una imagen JPG o PNG en varias hojas imprimibles para armar un póster grande con solapamiento de pegado.

La versión reconstruida usa un modelo físico preciso:

```text
ancho_final = columnas × ancho_hoja - (columnas - 1) × solapamiento
alto_final  = filas × alto_hoja - (filas - 1) × solapamiento
```

Cada página es un recorte exacto de esa superficie final. Por eso las zonas solapadas contienen los mismos píxeles y coinciden al pegar.

## Características

- Servidor web en Go sin dependencias externas.
- UI embebida en el binario para que funcione aunque se ejecute desde `dist/` u otra carpeta.
- Generación de PDF sin librerías de terceros.
- Soporte para JPG y PNG.
- Tamaños: A4, Carta, Oficio, Tabloide y A3.
- Orientación vertical u horizontal.
- Filas, columnas, solapamiento, DPI y calidad JPEG configurables.
- Guías de corte y numeración por hoja.
- Vista previa responsive con medidas reales.
- Límite de tamaño y validación de entrada.
- Limpieza automática de sesiones temporales.
- Docker y Docker Compose incluidos.

## Requisitos

- Go 1.23 o superior para compilar localmente.
- Docker opcional.

## Ejecutar en desarrollo

```bash
go run .
```

Abrir:

```text
http://localhost:8080
```

También puedes ejecutar el binario desde cualquier carpeta porque la interfaz viene embebida:

```bash
./dist/poster-splitter-linux-amd64
```

En Windows:

```powershell
.\dist\poster-splitter-windows-amd64.exe
```

Si quieres forzar una carpeta externa de interfaz durante desarrollo:

```bash
go run . -static static
```

## Compilar

Linux/macOS:

```bash
go build -trimpath -ldflags="-s -w" -o dist/poster-splitter .
```

Windows desde Linux/macOS:

```bash
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/poster-splitter-windows-amd64.exe .
```

## Docker

```bash
docker compose up -d --build
```

Abrir:

```text
http://localhost:8383
```

## Uso recomendado al imprimir

1. Genera el PDF.
2. En el visor de PDF selecciona **Tamaño real**, **Escala 100%** o **Actual size**.
3. Desactiva opciones como “ajustar a página”.
4. Imprime una página de prueba y revisa la regla de calibración.
5. Recorta siguiendo las líneas punteadas y pega usando las bandas de solapamiento.

## Límites de seguridad

- Tamaño máximo de subida: 25 MB.
- Dimensión máxima decodificada: 50 megapíxeles.
- Máximo de páginas por PDF: 100.
- DPI permitido: 72 a 300.
- Las imágenes subidas viven en memoria y expiran automáticamente.

## Estructura

```text
.
├── contexto/
├── internal/
│   ├── poster/   # cálculo físico, rasterizado y PDF
│   └── server/   # HTTP, sesiones y validaciones
├── static/
│   ├── css/
│   ├── js/
│   └── index.html
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── main.go
```
