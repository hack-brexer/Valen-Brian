# Sincronizador Valen-Brian

Un programa con botones grandes para compartir la web sin escribir comandos.

- **⬇️ Actualizar**: trae los cambios que ha subido tu amigo.
- **⬆️ Subir cambios**: envía lo que tú has cambiado (y de paso trae lo de tu amigo).
- **🌐 Abrir web**: abre la página en tu navegador.
- **Sincronización automática**: si la activáis los dos, cada 30 segundos se traen los cambios del otro y los tuyos se suben solos unos segundos después de guardar. No hay que pulsar nada.

## Cómo conseguirlo

1. Entra en el proyecto en GitHub y abre la carpeta **herramientas**:
   <https://github.com/hack-brexer/valen-brian/tree/main/herramientas>
2. Pulsa **Sincronizador.exe** y luego el botón de **descargar** (la flechita ⬇ arriba a la derecha).
3. Muévelo al **Escritorio** (o donde quieras).
   👉 Mejor fuera de la carpeta del proyecto, para tenerlo siempre a mano.

## Abrirlo la primera vez

1. Haz doble clic en **Sincronizador.exe**.
2. Windows puede mostrar una pantalla azul que dice **"Windows protegió su PC"**.
   Es normal: sale con cualquier programa nuevo que no sea de una gran empresa.
   Pulsa **"Más información"** y luego **"Ejecutar de todas formas"**. Solo pasa la primera vez.
3. Se abre una ventana en tu navegador con los botones.
4. El programa busca solo la carpeta del proyecto (normalmente `Documentos\GitHub\Valen-Brian`).
   Si no la encuentra, abre **Ajustes** → **Cambiar carpeta** y elígela.
5. En **Ajustes** escribe tu nombre y pulsa **Guardar**. Así tu amigo verá quién ha hecho cada cambio.

La primera vez que subas algo puede aparecer una ventana de GitHub para iniciar sesión. Inicia sesión y listo; no lo vuelve a pedir.

## Uso diario

- Si tenéis la **sincronización automática** activada, no tienes que hacer nada: edita, guarda y en menos de un minuto tu amigo lo tiene.
- Si no, pulsa **Actualizar** antes de empezar y **Subir cambios** al terminar.
- Para que se sincronice aunque no abras el programa, activa **"Abrir al encender el ordenador"**.
- Cerrar la pestaña del navegador **no** cierra el programa: sigue sincronizando en segundo plano. Para volver a ver los botones, haz doble clic otra vez en el archivo. Para cerrarlo del todo, pulsa **"Cerrar programa"** abajo a la derecha.

## Si los dos cambiáis lo mismo a la vez

Si tú y tu amigo cambiáis la misma línea del mismo archivo, el programa te avisa con un cuadro naranja y te pregunta:

- **Quedarme con MI versión**, o
- **Quedarme con la de MI AMIGO**.

Lo que no choca se junta solo. La versión que no elijas se guarda en una carpeta llamada **"Copias de seguridad Valen-Brian"**, al lado de la carpeta del proyecto, por si la necesitas.

Consejo: para que no pase, avisaos cuando vayáis a tocar el mismo archivo.

## Problemas

| Mensaje | Qué hacer |
| --- | --- |
| "No encuentro Git en este ordenador" | Instala Git para Windows desde <https://git-scm.com/download/win> (siguiente, siguiente…) y vuelve a abrir el programa. |
| "GitHub no te ha dejado entrar" | Instala Git para Windows (enlace de arriba). La próxima vez que subas te pedirá iniciar sesión en GitHub. |
| "No hay conexión con GitHub" | Revisa tu internet. Se volverá a intentar solo. |
| "Otro programa está usando la carpeta" | Espera unos segundos (GitHub Desktop puede estar trabajando) y vuelve a pulsar. |

## Para programadores

Código en Go, sin dependencias. El programa abre un pequeño servidor solo en este ordenador
(`127.0.0.1:47321`) y muestra la ventana en el navegador. Para compilar el `.exe`:

```sh
./build.sh
cp Sincronizador.exe ../Sincronizador.exe   # la copia que se descarga
```
