# Valen-Brian

Proyecto compartido de Valen y Brian.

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
