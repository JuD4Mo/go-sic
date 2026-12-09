package ui

import (
	"os"
	"strings"
)

// The interface is written in Spanish; en maps each visible Spanish string
// to English. Text primitives translate through L, so a string missing here
// simply shows in Spanish. Identity text (Go(sic), the tagline), numbers,
// hex colours and glyph runs are not keys and pass through untouched.

// Lang is the interface language: "es" or "en".
var Lang = "en"

// SetLang selects the language; anything but "es" means English.
func SetLang(l string) {
	if strings.HasPrefix(strings.ToLower(l), "es") {
		Lang = "es"
	} else {
		Lang = "en"
	}
}

// SystemLang guesses the language from the environment.
func SystemLang() string {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		if v := os.Getenv(k); v != "" && v != "C" && v != "POSIX" {
			return v
		}
	}
	return systemLocale()
}

// L translates s into the current language.
func L(s string) string {
	if Lang == "es" {
		return s
	}
	if t, ok := en[s]; ok {
		return t
	}
	return s
}

var en = map[string]string{
	// Top bar and tools
	"Abrir imagen  Ctrl O":    "Open image  Ctrl O",
	"Deshacer  Ctrl Z":        "Undo  Ctrl Z",
	"Rehacer  Ctrl Y":         "Redo  Ctrl Y",
	"Atajos  ?":               "Shortcuts  ?",
	"Exportar":                "Export",
	"Alejar  Ctrl −":          "Zoom out  Ctrl −",
	"Acercar  Ctrl +":         "Zoom in  Ctrl +",
	"Encajar  Ctrl 0":         "Fit  Ctrl 0",
	"Cuadrícula de celdas  G": "Cell grid  G",
	"Modo lienzo  F":          "Canvas mode  F",
	"Idioma · Language":       "Language · Idioma",
	"Mover  V  ·  espacio para mover desde cualquier herramienta": "Move  V  ·  hold space to move from any tool",
	"Zoom  Z  ·  clic acerca, Alt+clic aleja":                     "Zoom  Z  ·  click zooms in, Alt+click out",
	"Comparar  C  ·  arrastra la división":                        "Compare  C  ·  drag the divider",
	"Cuentagotas  K  ·  clic: tinta, Mayús+clic: fondo":           "Eyedropper  K  ·  click: ink, Shift+click: background",

	// Inspector tabs and sections
	"Ajustes":              "Adjust",
	"Presets":              "Presets",
	"Conversión":           "Conversion",
	"Caracteres":           "Characters",
	"Puntos":               "Dots",
	"Braille":              "Braille",
	"Columnas":             "Columns",
	"JUEGO DE CARACTERES":  "CHARACTER SET",
	"Trazar contornos":     "Trace contours",
	"Intensidad del trazo": "Contour strength",
	"DIFUSIÓN":             "DITHERING",
	"No":                   "None",
	"Tono":                 "Tone",
	"Luz":                  "Brightness",
	"Contraste":            "Contrast",
	"Gamma":                "Gamma",
	"Niveles automáticos":  "Auto levels",
	"Invertir":             "Invert",
	"Color":                "Colour",
	"Original":             "Original",
	"Monocromo":            "Monochrome",
	"Saturación":           "Saturation",
	"TINTA":                "INK",
	"FONDO":                "BACKGROUND",
	"TRANSPARENTE":         "TRANSPARENT",
	"Fondo transparente":   "Transparent background",
	"Efectos artísticos":   "Artistic effects",
	"Opcionales. No forman parte de la conversión y vienen apagados.": "Optional. They are not part of the conversion and start switched off.",
	"Pigmento":               "Pigment",
	"Lavado de acuarela":     "Watercolour wash",
	"Margen":                 "Margin",
	"Textura de papel":       "Paper texture",
	"Propia":                 "Custom",
	"Escribe tus caracteres": "Type your characters",
	"Del más denso al más claro; el último suele ser un espacio. Se aplica mientras escribes.": "From densest to lightest; the last is usually a space. Applies as you type.",
	"clic para escribir un valor":                          "click to type a value",
	"doble clic: valor por defecto · flechas: ajuste fino": "double-click: default · arrows: fine tune",

	// Character sets
	"Clásica":    "Classic",
	"Detallada":  "Detailed",
	"Tinta":      "Ink",
	"Hoja de té": "Tea leaf",
	"Lluvia":     "Rain",
	"Bloques":    "Blocks",
	"Haiku":      "Haiku",

	// Presets
	"Abre una imagen para ver cada preset aplicado a ella.":            "Open an image to see every preset applied to it.",
	"Cada preset parte de tu imagen y conserva el número de columnas.": "Each preset starts from your image and keeps the column count.",
	"usa efectos artísticos opcionales":                                "uses optional artistic effects",
	"Detalle":                                                          "Detail",
	"Semitono":                                                         "Halftone",
	"Terminal":                                                         "Terminal",
	"Plano técnico":                                                    "Blueprint",
	"Contornos":                                                        "Contours",
	"Sumi":                                                             "Sumi",
	"Acuarela":                                                         "Watercolour",

	// Export
	"FORMATO": "FORMAT",
	"Imagen de alta resolución, idéntica a lo que ves en el lienzo.": "High-resolution image, identical to what you see on the canvas.",
	"Texto vectorial: escala sin pérdida y sigue siendo editable.":   "Vector text: scales without loss and stays editable.",
	"Página autónoma con el texto coloreado, lista para la web.":     "Self-contained page with coloured text, ready for the web.",
	"Solo los caracteres. Sin color.":                                "Just the characters. No colour.",
	"Texto con color de 24 bits para terminales modernas.":           "24-bit colour text for modern terminals.",
	"Ancho en píxeles":            "Width in pixels",
	"ASCII estricto":              "strict ASCII",
	"contiene caracteres Unicode": "contains Unicode characters",
	"Resultado: %s":               "Result: %s",
	"Exportar %s…":                "Export %s…",
	"Copiar texto":                "Copy text",
	"Copiar ANSI":                 "Copy ANSI",

	// Status, toasts, errors
	"Sin imagen":                             "No image",
	"%d × %d celdas":                         "%d × %d cells",
	"Deshecho":                               "Undone",
	"Rehecho":                                "Redone",
	"Texto copiado":                          "Text copied",
	"ANSI copiado":                           "ANSI copied",
	"Guardado en %s":                         "Saved to %s",
	"Fondo %s":                               "Background %s",
	"Tinta %s":                               "Ink %s",
	"leyendo…":                               "reading…",
	"guardando…":                             "saving…",
	"leyendo el portapapeles…":               "reading the clipboard…",
	"primero abre una imagen":                "open an image first",
	"el portapapeles no contiene una imagen": "the clipboard holds no image",
	"no encontré cómo copiar: instala wl-clipboard o xclip": "no clipboard tool found: install wl-clipboard or xclip",
	"no pude abrir el portapapeles":                         "could not open the clipboard",
	"no pude copiar":                                        "could not copy",
	"sin memoria para el portapapeles":                      "out of memory for the clipboard",
	"ORIGINAL":                                              "ORIGINAL",
	"RESULTADO":                                             "RESULT",

	// Context menu
	"Exportar PNG…":            "Export PNG…",
	"Ctrl Mayús C":             "Ctrl Shift C",
	"Encajar en la vista":      "Fit to view",
	"Tamaño real de celda":     "Actual cell size",
	"Cuadrícula de celdas":     "Cell grid",
	"Comparar con el original": "Compare with original",
	"Modo lienzo":              "Canvas mode",

	// Shortcuts sheet
	"Atajos":                       "Shortcuts",
	"Archivo":                      "File",
	"abrir imagen":                 "open image",
	"imagen de ejemplo":            "sample image",
	"exportar PNG · TXT":           "export PNG · TXT",
	"copiar texto · ANSI":          "copy text · ANSI",
	"Ctrl C · Ctrl Mayús C":        "Ctrl C · Ctrl Shift C",
	"deshacer · rehacer":           "undo · redo",
	"Herramientas":                 "Tools",
	"mover":                        "move",
	"zoom (Alt: alejar)":           "zoom (Alt: out)",
	"comparar con el original":     "compare with original",
	"cuentagotas (Mayús: fondo)":   "eyedropper (Shift: background)",
	"espacio":                      "space",
	"mover temporalmente":          "move temporarily",
	"clic derecho":                 "right click",
	"menú del lienzo":              "canvas menu",
	"Vista":                        "View",
	"rueda":                        "wheel",
	"Ctrl 0 · doble clic":          "Ctrl 0 · double-click",
	"encajar":                      "fit",
	"tamaño real":                  "actual size",
	"modo lienzo":                  "canvas mode",
	"pantalla completa":            "full screen",
	"cuadrícula de celdas":         "cell grid",
	"ajustes · presets · exportar": "adjust · presets · export",
	"flechas":                      "arrows",
	"ajuste fino del control":      "fine-tune the control",
	"doble clic":                   "double-click",
	"restablecer el control":       "reset the control",
	"invertir":                     "invert",
	"esta lista":                   "this sheet",
	"Ctrl V":                       "Ctrl V",
	"pegar imagen":                 "paste image",

	// Welcome
	"ESTUDIO DE ARTE ASCII": "ASCII ART STUDIO",
	"La imagen,":            "Any image,",
	"escrita en":            "written in",
	"caracteres.":           "characters.",
	"Fotografías, ilustraciones, logotipos o pixel art, convertidos en texto que puedes ajustar, comparar y exportar con sus colores exactos.": "Photos, illustrations, logos or pixel art, turned into text you can tune, compare and export with its exact colours.",
	"Abrir imagen":                           "Open image",
	"Pegar":                                  "Paste",
	"o suelta un archivo en cualquier parte": "or drop a file anywhere",
	"EMPIEZA CON UN EJEMPLO":                 "START FROM AN EXAMPLE",
	"Paisaje":                                "Landscape",
	"Esfera":                                 "Sphere",
	"Emblema":                                "Emblem",
	"Pixel art":                              "Pixel art",
	"ejemplo":                                "sample",

	// Swatches
	"negro": "black", "carbón": "charcoal", "azul tinta": "ink blue", "bosque": "forest",
	"turquesa": "teal", "cielo": "sky", "rojo": "red", "terracota": "terracotta", "blanco": "white",
	"marfil": "ivory", "gris": "grey", "azul noche": "night blue",

	// Dialogs
	"Abrir imagen · Go(sic)": "Open image · Go(sic)",
	"Guardar · Go(sic)":      "Save · Go(sic)",
	"Imágenes":               "Images",
}
