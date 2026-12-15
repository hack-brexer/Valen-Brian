# Valen-Brian

Proyecto compartido de Valen y Brian.

> **La forma fácil:** descarga el programa **Sincronizador** (un botón **Actualizar** que trae lo último y publica lo tuyo, y otro para **Abrir web**).
> Instrucciones en [herramientas/sincronizador/LEEME.md](herramientas/sincronizador/LEEME.md).

## Empezar

1. Instala Git:

   ```powershell
   winget install --id Git.Git -e
   ```

2. Clona el repositorio (te pedirá iniciar sesión en GitHub):

   ```powershell
   git clone https://github.com/hack-brexer/Valen-Brian.git
   cd Valen-Brian
   ```

## Cómo trabajar juntos

- **Antes de empezar**, trae los últimos cambios:

  ```powershell
  git pull
  ```

- **Al terminar**, guarda y sube tu trabajo:

  ```powershell
  git add .
  git commit -m "Describe brevemente el cambio"
  git push
  ```

- Para cambios grandes, trabaja en una rama propia y únela a `main` con un *pull request* en GitHub:

  ```powershell
  git checkout -b nombre-de-la-rama
  git push -u origin nombre-de-la-rama
  ```

## Ver la web

La web es estática (`index.html` + `styles.css`), no hace falta instalar nada.

1. Trae los últimos cambios (`git pull` o "Fetch/Pull origin" en GitHub Desktop).
2. Abre la carpeta del proyecto y haz **doble clic en `index.html`**. Se abrirá en tu navegador.
3. Si cambias algo, guarda el archivo y pulsa F5 en el navegador para ver el cambio.

## Panel de administración (Forja)

`admin/` es el panel para administradores: resumen, fábrica de servicios, comparativa con los trámites más buscados en internet y catálogo. Se entra desde el enlace "Administración" del pie de la web.

- En internet, la carpeta `admin/` estará protegida con **Cloudflare Access**: solo entran los correos autorizados (en Cloudflare: Zero Trust → Access → Applications).
- Mientras tanto, hay una contraseña de prueba en `admin/admin.js` (`ADMIN_DEMO_PASSWORD`). **No es seguridad real**: cualquiera puede leer ese archivo.
- El catálogo se guarda en el navegador de cada uno (`localStorage`), no se comparte entre personas.
- Los índices de demanda son estimaciones orientativas, no datos medidos.
