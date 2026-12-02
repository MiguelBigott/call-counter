from pathlib import Path

from PIL import Image, ImageDraw, ImageFont


CARPETA = Path(__file__).resolve().parent
BARRAS = "#ece2cf"
DIAGONAL = "#c8483a"
FONDO_ICONO = "#16120e"
BORDE_ICONO = "#54442e"
FONDO_ASISTENTE = "#1f1f24"
ESCALA = 4


def dibujar_marca(dibujo, centro, ancho):
    escala = ancho / 328
    izquierda = centro[0] - ancho / 2
    arriba = centro[1] - 94 * escala

    def punto(x, y):
        return (round(izquierda + x * escala), round(arriba + y * escala))

    for x in (46, 112, 177, 243):
        dibujo.rounded_rectangle(
            (punto(x, 0), punto(x + 38, 188)),
            radius=round(19 * escala),
            fill=BARRAS,
        )

    inicio, fin = punto(16, 145), punto(311, 49)
    radio = round(16 * escala)
    dibujo.line((inicio, fin), fill=DIAGONAL, width=2 * radio)
    for x, y in (inicio, fin):
        dibujo.ellipse((x - radio, y - radio, x + radio, y + radio), fill=DIAGONAL)


def icono(tamano):
    lienzo = tamano * ESCALA
    imagen = Image.new("RGBA", (lienzo, lienzo))
    dibujo = ImageDraw.Draw(imagen)
    margen = round(lienzo * 0.04)
    dibujo.rounded_rectangle(
        (margen, margen, lienzo - margen - 1, lienzo - margen - 1),
        radius=round(lienzo * 0.21),
        fill=FONDO_ICONO,
        outline=BORDE_ICONO,
        width=max(1, round(lienzo * 0.012)),
    )
    dibujar_marca(dibujo, (lienzo / 2, lienzo / 2), lienzo * 0.77)
    return imagen.resize((tamano, tamano), Image.Resampling.LANCZOS)


def lateral():
    ancho, alto = 328, 628
    imagen = Image.new("RGB", (ancho * ESCALA, alto * ESCALA), FONDO_ASISTENTE)
    dibujo = ImageDraw.Draw(imagen)
    dibujo.rounded_rectangle(
        tuple(coordenada * ESCALA for coordenada in (65, 176, 263, 374)),
        radius=44 * ESCALA,
        fill=FONDO_ICONO,
        outline=BORDE_ICONO,
        width=2 * ESCALA,
    )
    dibujar_marca(dibujo, (164 * ESCALA, 275 * ESCALA), 153 * ESCALA)
    titulo = ImageFont.truetype("seguisb.ttf", size=38 * ESCALA)
    dibujo.text((164 * ESCALA, 430 * ESCALA), "Call Counter", "white", titulo, anchor="mm")
    return imagen.resize((ancho, alto), Image.Resampling.LANCZOS)


def guardar_icono(ruta, tamanos, **opciones):
    cuadros = [icono(tamano) for tamano in tamanos]
    cuadros[-1].save(
        ruta,
        sizes=[(tamano, tamano) for tamano in tamanos],
        append_images=cuadros[:-1],
        **opciones,
    )


if __name__ == "__main__":
    guardar_icono(
        CARPETA / "app.ico",
        (16, 20, 24, 32, 40, 48, 64, 96, 128, 256),
        bitmap_format="bmp",
    )
    guardar_icono(CARPETA.parent / "favicon.ico", (16, 32, 48))
    icono(1024).save(CARPETA.parent / "logo-contador.png")
    lateral().save(CARPETA / "lateral.bmp")
