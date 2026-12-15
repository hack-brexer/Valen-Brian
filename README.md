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

`admin.html` es el panel para administradores: resumen, fábrica de servicios, comparativa con las herramientas más buscadas en internet y catálogo. Se entra desde el enlace "Administración" del pie de la web.

- La contraseña de prueba está en `admin.js` (`ADMIN_DEMO_PASSWORD`). Cámbiala ahí.
- **No es seguridad real**: la web es estática y cualquiera puede leer `admin.js`. Para proteger el panel de verdad hace falta un servidor con inicio de sesión.
- El catálogo se guarda en el navegador de cada uno (`localStorage`), no se comparte entre personas.
- Los índices de demanda son estimaciones orientativas, no datos medidos.
