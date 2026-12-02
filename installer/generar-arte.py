from pathlib import Path

from PIL import Image, ImageDraw, ImageFont


CARPETA = Path(__file__).resolve().parent
TINTA = "#1f1f24"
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
            fill=TINTA,
        )

    inicio, fin = punto(16, 145), punto(311, 49)
    radio = round(16 * escala)
    dibujo.line((inicio, fin), fill=TINTA, width=2 * radio)
    for x, y in (inicio, fin):
        dibujo.ellipse((x - radio, y - radio, x + radio, y + radio), fill=TINTA)


def icono(tamano):
    lienzo = tamano * ESCALA
    imagen = Image.new("RGBA", (lienzo, lienzo))
    dibujo = ImageDraw.Draw(imagen)
    margen = round(lienzo * 0.04)
    dibujo.rounded_rectangle(
        (margen, margen, lienzo - margen - 1, lienzo - margen - 1),
        radius=round(lienzo * 0.21),
        fill="white",
        outline="#d8d8dc",
        width=max(1, round(lienzo * 0.012)),
    )
    dibujar_marca(dibujo, (lienzo / 2, lienzo / 2), lienzo * 0.77)
    return imagen.resize((tamano, tamano), Image.Resampling.LANCZOS)


def lateral():
    ancho, alto = 328, 628
    imagen = Image.new("RGB", (ancho * ESCALA, alto * ESCALA), TINTA)
    dibujo = ImageDraw.Draw(imagen)
    dibujo.rounded_rectangle(
        tuple(coordenada * ESCALA for coordenada in (65, 147, 263, 345)),
        radius=44 * ESCALA,
        fill="white",
    )
    dibujar_marca(dibujo, (164 * ESCALA, 246 * ESCALA), 153 * ESCALA)
    titulo = ImageFont.truetype("seguisb.ttf", size=38 * ESCALA)
    firma = ImageFont.truetype("segoeui.ttf", size=20 * ESCALA)
    dibujo.text((164 * ESCALA, 401 * ESCALA), "Call Counter", "white", titulo, anchor="mm")
    dibujo.text((164 * ESCALA, 452 * ESCALA), "Miguel Bigott", "#bdbdc5", firma, anchor="mm")
    return imagen.resize((ancho, alto), Image.Resampling.LANCZOS)


if __name__ == "__main__":
    tamanos = (16, 20, 24, 32, 40, 48, 64, 96, 128, 256)
    cuadros = [icono(tamano) for tamano in tamanos]
    cuadros[-1].save(
        CARPETA / "app.ico",
        sizes=[(tamano, tamano) for tamano in tamanos],
        append_images=cuadros[:-1],
        bitmap_format="bmp",
    )
    lateral().save(CARPETA / "lateral.bmp")
