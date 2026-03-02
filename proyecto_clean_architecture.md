# Proyecto Escuela: Chat

## Contexto

Este proyecto tiene como objetivo aplicar los principios de **Clean Architecture** en una aplicación simple pero completa. El foco está en el diseño del backend, la separación en capas y la inversión de dependencias. La UI es secundaria y debe ser lo mínimo necesario para interactuar con el sistema.

## Requerimiento

Construir una aplicación de chat donde los usuarios puedan enviar mensajes a una sala compartida. Cada mensaje tiene autor, texto y timestamp.

La aplicación debe permitir:

- Enviar un mensaje a la sala
- Listar los mensajes de la sala
- Eliminar un mensaje

## Restricciones técnicas

### Backend (Go)

La aplicación debe estar organizada en dos capas:

**Domain:** Define las entidades con su lógica de negocio y las interfaces que el dominio necesita para funcionar. El dominio no importa ningún paquete externo ni conoce detalles de implementación. Es el dominio quien dicta qué necesita, no los implementadores quienes dictan qué ofrecen. El dominio no son solo modelos de datos: contiene las reglas y validaciones del negocio.

**Client:** Contiene las implementaciones concretas y todo lo que es externo al sistema: el servidor HTTP, los persistors, la inyección de dependencias, y cualquier detalle de infraestructura.

### Persistencia

Se deben implementar **tres persistors intercambiables** para almacenar los mensajes:

1. **Memoria** — los datos viven solo mientras la aplicación está corriendo.
2. **Disco** — los datos se guardan en un archivo en el filesystem.
3. **SQLite** — los datos se guardan en una base de datos SQLite.

El persistor activo se debe poder seleccionar al iniciar la aplicación (por flag de línea de comandos o variable de entorno). El dominio no debe saber ni le debe importar cuál persistor está en uso.

### Frontend

Una interfaz web mínima en HTML, CSS y JavaScript puro que consuma la API HTTP del backend. Sin frameworks. Debe permitir realizar todas las operaciones del requerimiento.

### API HTTP

El backend debe exponer una API REST que la UI consume. Los endpoints deben cubrir las tres operaciones del requerimiento.

## Criterios de evaluación

- La capa de dominio no importa nada de las capas externas.
- Las interfaces están definidas en el dominio, en términos de lo que el dominio necesita.
- El dominio contiene lógica de negocio, no solo structs de datos.
- Se puede cambiar de persistor sin modificar una sola línea en domain.
- El código compila y funciona con los tres persistors.
- La estructura de carpetas refleja las dos capas.

## Duración estimada

4 a 5 horas.
