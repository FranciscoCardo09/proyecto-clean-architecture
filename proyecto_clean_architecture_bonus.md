# Proyecto Escuela: Chat — Bonus Track

## Requerimiento extra: Interfaces de servidor intercambiables

Así como el persistor es intercambiable sin que el dominio lo sepa, la forma en que la aplicación se expone al mundo exterior también debe serlo.

Se deben implementar **tres modos de servidor**:

1. **REST** — La aplicación se expone únicamente como API REST sobre HTTP.
2. **gRPC** — La aplicación se expone únicamente como servicio gRPC.
3. **Dual** — La aplicación expone ambas interfaces al mismo tiempo, REST y gRPC, cada una en su puerto.

El modo activo se debe poder seleccionar al iniciar la aplicación (por flag de línea de comandos o variable de entorno), de forma independiente al persistor elegido.

El dominio no debe saber ni le debe importar cómo está siendo consumido. La combinación de cualquier servidor con cualquier persistor debe funcionar sin modificar una sola línea en domain.

## Criterios de evaluación

- Se puede iniciar la aplicación en cualquiera de los tres modos de servidor.
- Cualquier modo de servidor funciona con cualquier persistor (9 combinaciones posibles).
- El dominio sigue sin importar nada de las capas externas.
- Las interfaces de servidor y los persistors se configuran de forma independiente.

## Duración estimada

2 a 3 horas adicionales.
