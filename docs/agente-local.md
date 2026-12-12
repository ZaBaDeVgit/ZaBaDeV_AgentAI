# Agente propio local (experimental)

`zabadev agent` es un primer agente conversacional de programación integrado en el CLI existente. Usa la API de Ollama directamente: **no incorpora Strands ni un modelo propio**. La documentación de [Strands sobre selección de modelos](https://strandsagents.com/docs/user-guide/harness/configure/model/) inspira el formato `proveedor/modelo`; las opciones y funcionalidades de Strands no son automáticamente compatibles.

## Instalar y arrancar

1. Instala Git, Go 1.24 o superior y [Ollama](https://ollama.com/download) en tu ordenador. Comprueba que Ollama está en marcha.
2. Descarga un modelo compatible con llamadas a herramientas, por ejemplo:

   ```bash
   ollama pull qwen2.5-coder:7b
   ```

3. En la carpeta de este repositorio, instala el CLI:

   ```bash
   go install ./cmd/zabadev
   ```

   Asegúrate de que `GOBIN` (o `GOPATH/bin`) esté en tu PATH. En Windows el ejecutable es `zabadev.exe`.
4. Entra en la carpeta del proyecto con el que quieres trabajar y ejecuta:

   ```bash
   zabadev agent
   # o elegir otro modelo descargado compatible con herramientas:
   zabadev agent --model ollama/nombre-del-modelo
   ```

Escribe tu petición y confirma cada lectura, escritura o comando con `s`; cualquier otra respuesta lo rechaza. `/exit` termina la sesión. El modelo predeterminado requiere varios GB de almacenamiento y RAM; la velocidad y calidad dependen del equipo. Hay modelos más pequeños, pero no todos siguen instrucciones o soportan herramientas correctamente.

## Coste y privacidad

Con Ollama ejecutándose **localmente** no necesitas clave ni pagas por petición y no hay una cuota impuesta por este agente. No es capacidad infinita: hay límites de memoria, contexto, hardware, tiempo y electricidad. La descarga del modelo necesita conexión; consulta su licencia antes de usarlo. El proveedor `ollama` usa por defecto `http://localhost:11434`; si cambias `OLLAMA_HOST` a un servidor remoto, los datos se enviarán a ese servidor. Los comandos shell que apruebes pueden acceder a Internet.

También existen adaptadores experimentales para `openai/`, `google/`, `groq/`, `openrouter/` y `custom/`, que envían la conversación y los resultados de herramientas al servicio configurado. Utilizan respectivamente `OPENAI_API_KEY`, `GOOGLE_API_KEY` (o `GEMINI_API_KEY`), `GROQ_API_KEY`, `OPENROUTER_API_KEY` y `CUSTOM_BASE_URL` (con `CUSTOM_API_KEY` opcional). Estos servicios pueden cobrar y aplicar límites, y no todos los modelos admiten herramientas o streaming. Verifica precios, disponibilidad y privacidad antes de usarlos. No publiques tus claves.

## Seguridad y limitaciones

- **No es un sandbox.** Cada llamada muestra su nombre y todos sus argumentos antes de pedir confirmación, incluidas las lecturas que podrían enviarse a un proveedor remoto. Revisa también rutas, contenido y comandos. El shell aprobado puede leer o modificar cualquier archivo accesible, ejecutar programas y conectarse a Internet; no se limita al directorio actual.
- No abras proyectos no fiables sin aislamiento de sistema operativo. Archivos y salidas pueden contener instrucciones maliciosas. No apruebes acceso a credenciales ni acciones que no comprendas; revisa el diff y prueba los cambios.
- Esta versión es experimental: herramientas de lectura y escritura de archivos y shell, respuestas en streaming e historial en memoria durante la sesión. No incluye memoria persistente, búsqueda integrada, edición por parches, interfaz gráfica, sandbox ni instalación automática de Ollama/modelos. El shell permite buscar texto con herramientas del sistema tras aprobación.
- La confirmación es por llamada; hay un límite de 20 rondas de herramientas por petición para evitar bucles. La lectura y salida de comandos están limitadas a 1 MiB; las operaciones shell tienen un plazo de dos minutos. La calidad depende del modelo.
