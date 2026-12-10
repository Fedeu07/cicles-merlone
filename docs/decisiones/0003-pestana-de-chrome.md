# 3. Abrir como pestaña de Chrome

Fecha: 2026-12-10 · Estado: Aceptada

## Contexto

En la notebook se usa Chrome todo el día con otras pestañas abiertas (YouTube, Mercado Pago, etc.). Se
pidió que el programa se abra ahí mismo, como una pestaña más, y no en otra ventana ni en otro navegador.

## Decisión

Al abrir el programa se ejecuta `chrome <url>`, que agrega una pestaña a la ventana existente. Se busca
Chrome en las ubicaciones habituales de cada sistema y, si no está, se usa el navegador predeterminado. Si
el programa ya estaba abierto, no se inicia otra copia: solo se abre otra pestaña.

## Consecuencias

- No hay ventana propia ni «modo aplicación»; la pestaña se puede poner en pantalla completa con F11.
- Como la interfaz convive con otras páginas, el servidor tiene protecciones contra peticiones de otros
  sitios (ver [arquitectura](../arquitectura.md#seguridad)).
