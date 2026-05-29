# Livestream

Aplicación de streaming de video con autenticación JWT. El frontend sirve un player HLS y el backend expone los segmentos de video protegidos por token.

## Requisitos

- Docker
- Docker Compose

## Configuración antes del build

**1. Agregar los segmentos de video**

Los archivos `.ts` no están incluidos en el repositorio. Copia tus segmentos en:

```
backend/segments/segment0.ts
backend/segments/segment1.ts
...
backend/segments/segment63.ts
```

El proyecto espera 64 segmentos nombrados `segment0.ts` a `segment63.ts`.

**2. Crear el archivo `.env`**

Creá un archivo `.env` en la raíz del proyecto con una clave secreta para JWT:

```
JWT_SECRET=tu_clave_secreta_aqui
```

## Levantar el proyecto

```bash
docker compose up --build
```

La aplicación queda disponible en `http://localhost`.
