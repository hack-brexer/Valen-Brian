# Sincronizador Valen-Brian

Un programa con dos botones para no tener que escribir comandos.

- **🔄 Actualizar**: te trae la última versión publicada (la hayas hecho tú, tu amigo o Claude) **y** publica lo que tú hayas cambiado. Debajo te dice exactamente qué ha pasado, por ejemplo *"Nuevo: 1 cambio publicado por Claude (21:18)"* o *"Has publicado tus cambios en 2 archivos"*.
- **🌐 Abrir web**: abre la página en tu navegador.
- **Actualizar automáticamente**: hace lo mismo que el botón, sola, cada 30 segundos.

## Cómo conseguirlo

1. Entra en el proyecto en GitHub y abre la carpeta **herramientas**:
   <https://github.com/hack-brexer/valen-brian/tree/main/herramientas>
2. Pulsa **Sincronizador.exe** y luego el botón de **descargar** (la flechita ⬇ arriba a la derecha).
3. Haz doble clic en él desde donde esté (Descargas, Escritorio o la carpeta del proyecto).
   El programa se instala solo en tu ordenador la primera vez, y **se actualiza solo** cuando hay versión nueva.

## Abrirlo la primera vez

1. Haz doble clic en **Sincronizador.exe**.
2. Windows puede mostrar una pantalla azul que dice **"Windows protegió su PC"**.
   Es normal: sale con cualquier programa nuevo que no sea de una gran empresa.
   Pulsa **"Más información"** y luego **"Ejecutar de todas formas"**. Solo pasa la primera vez.
3. Se abre una ventana en tu navegador con los botones.
4. El programa busca solo la carpeta del proyecto (normalmente `Documentos\GitHub\Valen-Brian`).
   Si no la encuentra, abre **Ajustes** → **Cambiar carpeta** y elígela.
5. En **Ajustes** escribe tu nombre y pulsa **Guardar**. Así tu amigo verá quién ha hecho cada cambio.

La primera vez que publiques algo puede aparecer una ventana de GitHub para iniciar sesión. Inicia sesión y listo; no lo vuelve a pedir.

## Uso diario

- Pulsa **Actualizar** cuando quieras ver lo último o publicar lo tuyo. Es el único botón que necesitas.
- Si activas **Actualizar automáticamente**, ni eso: edita, guarda y en menos de un minuto está publicado.
- Para que se actualice aunque no abras el programa, activa **"Abrir al encender el ordenador"**.
- Cerrar la pestaña del navegador **no** cierra el programa: sigue funcionando en segundo plano. Para volver a ver los botones, haz doble clic otra vez en el archivo. Para cerrarlo del todo, pulsa **"Cerrar programa"** abajo a la derecha.

## Si dos personas cambian lo mismo a la vez

Si tú y otra persona (tu amigo o Claude) cambiáis la misma línea del mismo archivo, el programa te avisa con un cuadro naranja y te pregunta:

- **Quedarme con MI versión**, o
- **Quedarme con la versión PUBLICADA**.

Lo que no choca se junta solo. La versión que no elijas se guarda en una carpeta llamada **"Copias de seguridad Valen-Brian"**, al lado de la carpeta del proyecto, por si la necesitas.

Consejo: para que no pase, avisaos cuando vayáis a tocar el mismo archivo.

## Problemas

| Mensaje | Qué hacer |
| --- | --- |
| "No encuentro Git en este ordenador" | Instala Git para Windows desde <https://git-scm.com/download/win> (siguiente, siguiente…) y vuelve a abrir el programa. |
| "GitHub no te ha dejado entrar" | Instala Git para Windows (enlace de arriba). La próxima vez que actualices te pedirá iniciar sesión en GitHub. |
| "No hay conexión con GitHub" | Revisa tu internet. Se volverá a intentar solo. |
| "Otro programa está usando la carpeta" | Espera unos segundos (GitHub Desktop puede estar trabajando) y vuelve a pulsar. |

## Para programadores

Código en Go, sin dependencias. El programa abre un pequeño servidor solo en este ordenador
(`127.0.0.1:47321`) y muestra la ventana en el navegador. Para compilar el `.exe`:

```sh
# 1. Sube el número de versionMarker en version.go (los programas ya instalados
#    solo se actualizan solos si el número es mayor).
./build.sh
cp Sincronizador.exe ../Sincronizador.exe   # la copia que se descarga
```

El programa se copia a `%LOCALAPPDATA%\ValenBrianSync\` y se ejecuta desde allí, para que
Windows no bloquee `herramientas/Sincronizador.exe` dentro del proyecto al actualizar.
