# Plan de desarrollo

## Idea
Hacer un juego del ahorcado donde el usuario adivine una palabra.

## Proceso
Primero definí una palabra y mostré guiones según su tamaño.

Después hice que el usuario pudiera ingresar letras desde la consola.

Luego agregué la validación para saber si la letra está en la palabra o no.

Si la letra es correcta, se muestra en el lugar correspondiente.
Si es incorrecta, se resta un intento y se dibuja una parte del ahorcado.

También agregué una lista para guardar las letras usadas y evitar que se repitan.

## Estructuras usadas
- Slice para el progreso de la palabra
- Slice para letras usadas
- Variable para intentos

## Pruebas
Se probó que:
- El jugador pueda ganar
- El jugador pierda cuando se acaban los intentos
- No se puedan repetir letras